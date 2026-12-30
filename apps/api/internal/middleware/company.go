package middleware

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/domain"
)

const ContextCompanyIDKey = "auth_company_id"

type CompanyLookup interface {
	GetActiveCompanyByUserID(ctx context.Context, userID int64) (sqlcgen.Company, error)
}

// RequireApprovedCompany 强校验：普通用户必须已绑定企业且企业 KYB 状态为 approved 才允许发岗/管理岗位
func RequireApprovedCompany(lookup CompanyLookup) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid, ok := GetUserID(c)
		if !ok || uid <= 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": domain.ErrUnauthorized})
			return
		}
		company, err := lookup.GetActiveCompanyByUserID(c.Request.Context(), uid)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error": domain.NewAppError(http.StatusForbidden, "COMPANY_NOT_BOUND", "发布招聘信息前，请先完成企业信息绑定与官方认证"),
				})
				return
			}
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": domain.ErrInternal})
			return
		}

		switch company.VerifyStatus {
		case domain.CompanyStatusApproved:
			c.Set(ContextCompanyIDKey, company.ID)
			c.Next()
		case domain.CompanyStatusPending:
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": domain.NewAppError(http.StatusForbidden, "COMPANY_PENDING_REVIEW", "您的企业认证正在人工审核中，通过后将自动解锁发岗权限"),
			})
		case domain.CompanyStatusRejected:
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": domain.NewAppError(http.StatusForbidden, "COMPANY_REJECTED", "您的企业认证未通过，请查看驳回原因并修改资料后重新提交"),
			})
		case domain.CompanyStatusSuspended:
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": domain.NewAppError(http.StatusForbidden, "COMPANY_SUSPENDED", "该企业已被平台封禁，无法创建或修改岗位"),
			})
		default:
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": domain.NewAppError(http.StatusForbidden, "COMPANY_NOT_APPROVED", "企业尚未通过官方认证，禁止发布岗位"),
			})
		}
	}
}

func GetCompanyID(c *gin.Context) (int64, bool) {
	v, exists := c.Get(ContextCompanyIDKey)
	if !exists {
		return 0, false
	}
	id, ok := v.(int64)
	return id, ok
}
