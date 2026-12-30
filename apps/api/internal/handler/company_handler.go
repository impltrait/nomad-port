package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/middleware"
	"github.com/nomad-port/api/internal/service"
)

type CompanyHandler struct {
	companies *service.CompanyService
}

func NewCompanyHandler(companies *service.CompanyService) *CompanyHandler {
	return &CompanyHandler{companies: companies}
}

func (h *CompanyHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	items, err := h.companies.List(c.Request.Context(), c.Query("verify_status"), c.Query("q"), page, pageSize)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, gin.H{"items": items, "page": page, "page_size": pageSize})
}

func (h *CompanyHandler) GetBySlug(c *gin.Context) {
	detail, err := h.companies.GetBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, detail)
}

func (h *CompanyHandler) Create(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	var in service.CreateCompanyInput
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	company, err := h.companies.Create(c.Request.Context(), uid, in)
	if err != nil {
		handleErr(c, err)
		return
	}
	created(c, company)
}
