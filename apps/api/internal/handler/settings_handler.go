package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/middleware"
	"github.com/nomad-port/api/internal/platform/postgres"
)

type SettingsHandler struct {
	writer *sqlcgen.Queries
	reader *sqlcgen.Queries
}

func NewSettingsHandler(pools *postgres.Pools) *SettingsHandler {
	return &SettingsHandler{
		writer: sqlcgen.New(pools.Writer),
		reader: sqlcgen.New(pools.Reader),
	}
}

// PublicSettings 对外暴露安全配置（仅启用哪些支付方式、定价、备案号，绝不泄露密钥）
func (h *SettingsHandler) PublicSettings(c *gin.Context) {
	out := map[string]any{
		"wechat_pay_enabled": true,
		"alipay_enabled":     true,
		"site_name":          "Nomad Port",
		"icp_number":         "",
	}
	if s, err := h.reader.GetSystemSetting(c.Request.Context(), "payment_config"); err == nil {
		var pc map[string]any
		if json.Unmarshal(s.Value, &pc) == nil {
			if wp, okMap := pc["wechat_pay"].(map[string]any); okMap {
				out["wechat_pay_enabled"] = wp["enabled"]
			}
			if ap, okMap := pc["alipay"].(map[string]any); okMap {
				out["alipay_enabled"] = ap["enabled"]
			}
			if pr, okMap := pc["pricing"].(map[string]any); okMap {
				out["pricing"] = pr
			}
		}
	}
	if s, err := h.reader.GetSystemSetting(c.Request.Context(), "platform_config"); err == nil {
		var plc map[string]any
		if json.Unmarshal(s.Value, &plc) == nil {
			if v, okS := plc["site_name"]; okS {
				out["site_name"] = v
			}
			if v, okS := plc["icp_number"]; okS {
				out["icp_number"] = v
			}
		}
	}
	ok(c, out)
}

func (h *SettingsHandler) AdminListSettings(c *gin.Context) {
	items, err := h.reader.ListSystemSettings(c.Request.Context())
	if err != nil {
		handleErr(c, err)
		return
	}
	result := make(map[string]json.RawMessage, len(items))
	for _, item := range items {
		result[item.Key] = json.RawMessage(item.Value)
	}
	ok(c, result)
}

func (h *SettingsHandler) AdminUpdateSetting(c *gin.Context) {
	uid, _ := middleware.GetUserID(c)
	key := strings.TrimSpace(c.Param("key"))
	if key != "payment_config" && key != "platform_config" {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_SETTING_KEY", "仅支持配置 payment_config 或 platform_config"))
		return
	}
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "配置 JSON 格式错误"))
		return
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		handleErr(c, domain.ErrInternal)
		return
	}
	updated, err := h.writer.UpsertSystemSetting(c.Request.Context(), key, raw, uid)
	if err != nil {
		handleErr(c, err)
		return
	}
	_, _ = h.writer.InsertAuditLog(c.Request.Context(), sqlcgen.InsertAuditLogParams{
		OperatorID: uid,
		TargetType: "setting",
		TargetID:   0,
		Action:     "update",
		FromStatus: key,
		ToStatus:   key,
		Reason:     "管理员更新系统配置: " + key,
	})
	ok(c, gin.H{"key": updated.Key, "value": json.RawMessage(updated.Value), "updated_at": updated.UpdatedAt})
}

func (h *SettingsHandler) AdminListUsers(c *gin.Context) {
	var qPtr *string
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		qPtr = &q
	}
	items, err := h.reader.AdminListUsers(c.Request.Context(), qPtr, 100, 0)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, items)
}

func (h *SettingsHandler) AdminUpdateUser(c *gin.Context) {
	operatorID, _ := middleware.GetUserID(c)
	targetID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || targetID <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "无效的用户 ID"))
		return
	}
	var in struct {
		Role   string `json:"role"`
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	if in.Role != domain.RoleSeeker && in.Role != domain.RoleReviewer && in.Role != domain.RoleAdmin {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ROLE", "角色仅支持 seeker / reviewer / admin"))
		return
	}
	if in.Status != "active" && in.Status != "suspended" {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_STATUS", "状态仅支持 active / suspended"))
		return
	}
	if targetID == operatorID && (in.Role != domain.RoleAdmin || in.Status != "active") {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "SELF_LOCKOUT", "禁止降级或封禁当前登录的管理员账号"))
		return
	}
	existing, err := h.reader.GetUserByID(c.Request.Context(), targetID)
	if err != nil {
		handleErr(c, domain.ErrNotFound)
		return
	}
	updated, err := h.writer.AdminUpdateUserRoleStatus(c.Request.Context(), targetID, in.Role, in.Status)
	if err != nil {
		handleErr(c, err)
		return
	}
	_, _ = h.writer.InsertAuditLog(c.Request.Context(), sqlcgen.InsertAuditLogParams{
		OperatorID: operatorID,
		TargetType: "user",
		TargetID:   targetID,
		Action:     "update",
		FromStatus: existing.Role + "/" + existing.Status,
		ToStatus:   updated.Role + "/" + updated.Status,
		Reason:     "管理员调整用户角色与状态",
	})
	ok(c, updated)
}
