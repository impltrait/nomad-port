package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/middleware"
	"github.com/nomad-port/api/internal/service"
)

type FeedbackHandler struct {
	feedbacks *service.FeedbackService
}

func NewFeedbackHandler(feedbacks *service.FeedbackService) *FeedbackHandler {
	return &FeedbackHandler{feedbacks: feedbacks}
}

func (h *FeedbackHandler) Submit(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	jobID, err := strconv.ParseInt(c.Param("slug"), 10, 64)
	if err != nil || jobID <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "无效的岗位 ID"))
		return
	}
	var in service.CreateFeedbackInput
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	fb, err := h.feedbacks.Submit(c.Request.Context(), jobID, uid, in)
	if err != nil {
		handleErr(c, err)
		return
	}
	created(c, fb)
}

func (h *FeedbackHandler) ListByJob(c *gin.Context) {
	jobID, err := strconv.ParseInt(c.Param("slug"), 10, 64)
	if err != nil || jobID <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "无效的岗位 ID"))
		return
	}
	res, err := h.feedbacks.ListByJob(c.Request.Context(), jobID)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, res)
}
