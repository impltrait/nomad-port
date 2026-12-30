package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/middleware"
	"github.com/nomad-port/api/internal/service"
)

type SubscriptionHandler struct {
	subs *service.SubscriptionService
}

func NewSubscriptionHandler(subs *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{subs: subs}
}

func (h *SubscriptionHandler) List(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	items, err := h.subs.ListByUser(c.Request.Context(), uid)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, items)
}

func (h *SubscriptionHandler) Upsert(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	var in service.UpsertSubscriptionInput
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	sub, err := h.subs.Upsert(c.Request.Context(), uid, in)
	if err != nil {
		handleErr(c, err)
		return
	}
	created(c, sub)
}

func (h *SubscriptionHandler) Toggle(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "无效的订阅 ID"))
		return
	}
	var in struct {
		IsActive bool `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	sub, err := h.subs.Toggle(c.Request.Context(), id, uid, in.IsActive)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, sub)
}

func (h *SubscriptionHandler) Delete(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "无效的订阅 ID"))
		return
	}
	if err := h.subs.Delete(c.Request.Context(), id, uid); err != nil {
		handleErr(c, err)
		return
	}
	ok(c, gin.H{"deleted": true})
}
