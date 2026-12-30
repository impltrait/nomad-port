package handler

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/middleware"
	"github.com/nomad-port/api/internal/service"
)

type EmployerHandler struct {
	employer *service.EmployerService
}

func NewEmployerHandler(employer *service.EmployerService) *EmployerHandler {
	return &EmployerHandler{employer: employer}
}

func (h *EmployerHandler) GetMyCompany(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	company, err := h.employer.GetMyCompany(c.Request.Context(), uid)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, company)
}

func (h *EmployerHandler) SubmitCompanyKYB(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	var in service.CompanyKYBInput
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	company, err := h.employer.SubmitCompanyKYB(c.Request.Context(), uid, in)
	if err != nil {
		handleErr(c, err)
		return
	}
	created(c, company)
}

func (h *EmployerHandler) UpdateCompanyKYB(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	var in service.CompanyKYBInput
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	company, err := h.employer.UpdateCompanyKYB(c.Request.Context(), uid, in)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, company)
}

func (h *EmployerHandler) ListJobs(c *gin.Context) {
	cid, exists := middleware.GetCompanyID(c)
	if !exists {
		handleErr(c, domain.ErrForbidden)
		return
	}
	items, err := h.employer.ListCompanyJobs(c.Request.Context(), cid)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, items)
}

func (h *EmployerHandler) CreateJob(c *gin.Context) {
	uid, okU := middleware.GetUserID(c)
	cid, okC := middleware.GetCompanyID(c)
	if !okU || !okC {
		handleErr(c, domain.ErrForbidden)
		return
	}
	var in service.EmployerJobInput
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	job, err := h.employer.CreateJob(c.Request.Context(), uid, cid, in)
	if err != nil {
		handleErr(c, err)
		return
	}
	created(c, job)
}

func (h *EmployerHandler) UpdateJob(c *gin.Context) {
	cid, okC := middleware.GetCompanyID(c)
	if !okC {
		handleErr(c, domain.ErrForbidden)
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "无效的岗位 ID"))
		return
	}
	var in service.EmployerJobInput
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	res, err := h.employer.UpdateJob(c.Request.Context(), cid, id, in)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, res)
}

func (h *EmployerHandler) SubmitJob(c *gin.Context) {
	cid, okC := middleware.GetCompanyID(c)
	if !okC {
		handleErr(c, domain.ErrForbidden)
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "无效的岗位 ID"))
		return
	}
	job, err := h.employer.SubmitJob(c.Request.Context(), cid, id)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, job)
}

func (h *EmployerHandler) CloseJob(c *gin.Context) {
	cid, okC := middleware.GetCompanyID(c)
	if !okC {
		handleErr(c, domain.ErrForbidden)
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "无效的岗位 ID"))
		return
	}
	job, err := h.employer.CloseJob(c.Request.Context(), cid, id)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, job)
}

// UploadLicense 支持上传营业执照图片（本地对象存储适配，生产可无缝切换 S3/OSS）
func (h *EmployerHandler) UploadLicense(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "FILE_REQUIRED", "请选择要上传的营业执照图片"))
		return
	}
	if file.Size > 5*1024*1024 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "FILE_TOO_LARGE", "营业执照图片大小不能超过 5MB"))
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_FILE_TYPE", "仅支持 JPG / PNG / WEBP 格式图片"))
		return
	}
	dir := filepath.Join("uploads", "licenses")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		handleErr(c, domain.ErrInternal)
		return
	}
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	name := "lic_" + hex.EncodeToString(b) + ext
	dst := filepath.Join(dir, name)
	if err := c.SaveUploadedFile(file, dst); err != nil {
		handleErr(c, domain.ErrInternal)
		return
	}
	created(c, gin.H{"url": "/uploads/licenses/" + name})
}
