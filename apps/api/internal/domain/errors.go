package domain

import (
	"errors"
	"net/http"
)

type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"-"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(status int, code, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: status,
	}
}

var (
	ErrUnauthorized = NewAppError(http.StatusUnauthorized, "UNAUTHORIZED", "请先登录后再操作")
	ErrForbidden    = NewAppError(http.StatusForbidden, "FORBIDDEN", "没有权限执行此操作")
	ErrNotFound     = NewAppError(http.StatusNotFound, "NOT_FOUND", "请求的资源不存在")
	ErrConflict     = NewAppError(http.StatusConflict, "CONFLICT", "数据已存在，请勿重复提交")
	ErrRateLimited  = NewAppError(http.StatusTooManyRequests, "RATE_LIMITED", "请求过于频繁，请稍后再试")
	ErrInternal     = NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "服务内部错误，请稍后重试")
)

func AsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}
