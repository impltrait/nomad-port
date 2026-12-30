package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/middleware"
	"github.com/nomad-port/api/internal/service"
)

type MatchHandler struct {
	match *service.MatchService
}

func NewMatchHandler(match *service.MatchService) *MatchHandler {
	return &MatchHandler{match: match}
}

func (h *MatchHandler) GetProfile(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	profile, err := h.match.GetProfile(c.Request.Context(), uid)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, profile)
}

func (h *MatchHandler) SaveProfile(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	var in service.UpsertResumeInput
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	profile, err := h.match.SaveProfile(c.Request.Context(), uid, in)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, profile)
}

func (h *MatchHandler) MatchMine(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	items, err := h.match.MatchJobsForUser(c.Request.Context(), uid, 20)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, items)
}

func (h *MatchHandler) Preview(c *gin.Context) {
	var in service.UpsertResumeInput
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	items, err := h.match.PreviewMatch(c.Request.Context(), in, 15)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, items)
}
