package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/middleware"
	"github.com/nomad-port/api/internal/service"
)

type AdminHandler struct {
	admin *service.AdminService
}

func NewAdminHandler(admin *service.AdminService) *AdminHandler {
	return &AdminHandler{admin: admin}
}

func (h *AdminHandler) ListCompaniesForReview(c *gin.Context) {
	status := c.DefaultQuery("status", "pending")
	items, err := h.admin.ListCompaniesForReview(c.Request.Context(), status)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, items)
}

func (h *AdminHandler) ApproveCompany(c *gin.Context) {
	uid, _ := middleware.GetUserID(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "无效的企业 ID"))
		return
	}
	var in struct {
		IsOutsourcingAgency bool `json:"is_outsourcing_agency"`
	}
	_ = c.ShouldBindJSON(&in)
	res, err := h.admin.ApproveCompany(c.Request.Context(), id, uid, in.IsOutsourcingAgency)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, res)
}

func (h *AdminHandler) RejectCompany(c *gin.Context) {
	uid, _ := middleware.GetUserID(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "无效的企业 ID"))
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	res, err := h.admin.RejectCompany(c.Request.Context(), id, uid, in.Reason)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, res)
}

func (h *AdminHandler) SuspendCompany(c *gin.Context) {
	uid, _ := middleware.GetUserID(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "无效的企业 ID"))
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	res, err := h.admin.SuspendCompany(c.Request.Context(), id, uid, in.Reason)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, res)
}

func (h *AdminHandler) ListJobsForReview(c *gin.Context) {
	status := c.DefaultQuery("status", "pending_review")
	items, err := h.admin.ListJobsForReview(c.Request.Context(), status)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, items)
}

func (h *AdminHandler) ApproveJob(c *gin.Context) {
	uid, _ := middleware.GetUserID(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "无效的岗位 ID"))
		return
	}
	res, err := h.admin.ApproveJob(c.Request.Context(), id, uid)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, res)
}

func (h *AdminHandler) RejectJob(c *gin.Context) {
	uid, _ := middleware.GetUserID(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "无效的岗位 ID"))
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	res, err := h.admin.RejectJob(c.Request.Context(), id, uid, in.Reason)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, res)
}

func (h *AdminHandler) ListAuditLogs(c *gin.Context) {
	items, err := h.admin.ListAuditLogs(c.Request.Context(), c.Query("target_type"))
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, items)
}

func (h *AdminHandler) ListPendingFeedbacks(c *gin.Context) {
	items, err := h.admin.ListPendingFeedbacks(c.Request.Context())
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, items)
}

func (h *AdminHandler) ReviewFeedback(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "无效的反馈 ID"))
		return
	}
	var in struct {
		ReviewStatus string `json:"review_status"`
		Note         string `json:"note"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	row, err := h.admin.ReviewFeedback(c.Request.Context(), id, uid, in.ReviewStatus, in.Note)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, row)
}
