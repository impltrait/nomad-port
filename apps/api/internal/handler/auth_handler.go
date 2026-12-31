package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/middleware"
	"github.com/nomad-port/api/internal/service"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Captcha(c *gin.Context) {
	ch, err := h.auth.GenerateCaptcha(c.Request.Context())
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, ch)
}

func (h *AuthHandler) Register(c *gin.Context) {
	var in service.RegisterInput
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	res, err := h.auth.Register(c.Request.Context(), in)
	if err != nil {
		handleErr(c, err)
		return
	}
	created(c, res)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var in service.LoginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	res, err := h.auth.Login(c.Request.Context(), in)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, res)
}

func (h *AuthHandler) Me(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	user, err := h.auth.GetProfile(c.Request.Context(), uid)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, user)
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	var in service.UpdateProfileInput
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	user, err := h.auth.UpdateProfile(c.Request.Context(), uid, in)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, user)
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	var in struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	if err := h.auth.ChangePassword(c.Request.Context(), uid, in.CurrentPassword, in.NewPassword); err != nil {
		handleErr(c, err)
		return
	}
	ok(c, gin.H{"updated": true})
}
