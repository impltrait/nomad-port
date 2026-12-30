package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/middleware"
	"github.com/nomad-port/api/internal/service"
)

type JobHandler struct {
	jobs *service.JobService
}

func NewJobHandler(jobs *service.JobService) *JobHandler {
	return &JobHandler{jobs: jobs}
}

func (h *JobHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var tags []string
	if rawTags := c.Query("tags"); rawTags != "" {
		tags = append(tags, strings.Split(rawTags, ",")...)
	}
	if single := c.Query("tag"); single != "" {
		tags = append(tags, single)
	}

	var isOutsourcing *bool
	if v := c.Query("is_outsourcing"); v != "" {
		b := v == "true" || v == "1"
		isOutsourcing = &b
	}

	var featuredOnly *bool
	if v := c.Query("featured_only"); v == "true" || v == "1" {
		b := true
		featuredOnly = &b
	}

	res, err := h.jobs.ListPublished(c.Request.Context(), service.JobFilter{
		Q:                  c.Query("q"),
		Category:           c.Query("category"),
		WorkMode:           c.Query("work_mode"),
		SourceType:         c.Query("source_type"),
		SocialSecurityType: c.Query("social_security_type"),
		EnglishLevel:       c.Query("english_level"),
		IsOutsourcing:      isOutsourcing,
		FeaturedOnly:       featuredOnly,
		Tags:               tags,
		Page:               page,
		PageSize:           pageSize,
	})
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, res)
}

func (h *JobHandler) Meta(c *gin.Context) {
	meta, err := h.jobs.GetMeta(c.Request.Context())
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, meta)
}

func (h *JobHandler) GetBySlug(c *gin.Context) {
	res, err := h.jobs.GetPublishedBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, res)
}

func (h *JobHandler) Create(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	var in service.CreateJobInput
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	job, err := h.jobs.Create(c.Request.Context(), uid, c.GetString(middleware.ContextRoleKey), in)
	if err != nil {
		handleErr(c, err)
		return
	}
	created(c, job)
}
