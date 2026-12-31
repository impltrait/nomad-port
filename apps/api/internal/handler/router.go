package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nomad-port/api/internal/config"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/middleware"
	"github.com/nomad-port/api/internal/platform/auth"
	"github.com/nomad-port/api/internal/platform/postgres"
	redisplat "github.com/nomad-port/api/internal/platform/redis"
)

type RouterDeps struct {
	Config        *config.Config
	Pools         *postgres.Pools
	RateLimiter   *redisplat.RateLimiter
	Tokens        *auth.TokenManager
	CompanyLookup middleware.CompanyLookup
	Auth          *AuthHandler
	Jobs          *JobHandler
	Companies     *CompanyHandler
	Feedbacks     *FeedbackHandler
	Employer      *EmployerHandler
	Admin         *AdminHandler
	Settings      *SettingsHandler
	PRDv1         *PRDv1Handler
	Subscriptions *SubscriptionHandler
	Orders        *OrderHandler
	Match         *MatchHandler
}

func NewRouter(d RouterDeps) *gin.Engine {
	if d.Config.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(middleware.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS(d.Config.CORSAllowedOrigins))

	r.Static("/uploads", "./uploads")

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/readyz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := d.Pools.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	readRL := middleware.RateLimit(d.RateLimiter, "read", d.Config.RateLimitReadRPM, time.Minute)
	writeRL := middleware.RateLimit(d.RateLimiter, "write", d.Config.RateLimitWriteRPM, time.Minute)
	requireApprovedCompany := middleware.RequireApprovedCompany(d.CompanyLookup)

	v1 := r.Group("/api/v1")
	v1.Use(middleware.OptionalAuth(d.Tokens))

	// Auth
	authGroup := v1.Group("/auth")
	{
		authGroup.GET("/captcha", readRL, d.Auth.Captcha)
		authGroup.POST("/register", writeRL, d.Auth.Register)
		authGroup.POST("/login", writeRL, d.Auth.Login)
		authGroup.GET("/me", middleware.RequireAuth(d.Tokens), d.Auth.Me)
		authGroup.PUT("/profile", middleware.RequireAuth(d.Tokens), writeRL, d.Auth.UpdateProfile)
		authGroup.PUT("/password", middleware.RequireAuth(d.Tokens), writeRL, d.Auth.ChangePassword)
	}

	v1.GET("/settings/public", readRL, d.Settings.PublicSettings)

	// C 端求职
	jobsGroup := v1.Group("/jobs")
	{
		jobsGroup.GET("", readRL, d.Jobs.List)
		jobsGroup.GET("/meta", readRL, d.Jobs.Meta)
		jobsGroup.GET("/:slug", readRL, d.Jobs.GetBySlug)
		jobsGroup.GET("/:slug/feedbacks", readRL, d.Feedbacks.ListByJob)
		jobsGroup.POST("/:slug/feedbacks", middleware.RequireAuth(d.Tokens), writeRL, d.Feedbacks.Submit)
	}

	compGroup := v1.Group("/companies")
	{
		compGroup.GET("", readRL, d.Companies.List)
		compGroup.GET("/:slug", readRL, d.Companies.GetBySlug)
	}

	favGroup := v1.Group("/favorites")
	favGroup.Use(middleware.RequireAuth(d.Tokens))
	{
		favGroup.GET("", d.PRDv1.ListFavorites)
		favGroup.POST("/:jobId", writeRL, d.PRDv1.AddFavorite)
		favGroup.DELETE("/:jobId", writeRL, d.PRDv1.RemoveFavorite)
	}

	subGroup := v1.Group("/subscriptions")
	subGroup.Use(middleware.RequireAuth(d.Tokens))
	{
		subGroup.GET("", d.Subscriptions.List)
		subGroup.POST("", writeRL, d.Subscriptions.Upsert)
		subGroup.PATCH("/:id", writeRL, d.Subscriptions.Toggle)
		subGroup.DELETE("/:id", writeRL, d.Subscriptions.Delete)
	}

	orderGroup := v1.Group("/orders")
	{
		orderGroup.GET("/catalog", readRL, d.Orders.Catalog)
		orderGroup.GET("", middleware.RequireAuth(d.Tokens), d.Orders.List)
		orderGroup.POST("", middleware.RequireAuth(d.Tokens), writeRL, d.Orders.Create)
		orderGroup.POST("/:orderNo/mock-pay", middleware.RequireAuth(d.Tokens), writeRL, d.Orders.MockPay)
	}

	matchGroup := v1.Group("/match")
	{
		matchGroup.POST("/preview", writeRL, d.Match.Preview)
		matchGroup.GET("/profile", middleware.RequireAuth(d.Tokens), d.Match.GetProfile)
		matchGroup.PUT("/profile", middleware.RequireAuth(d.Tokens), writeRL, d.Match.SaveProfile)
		matchGroup.GET("/jobs", middleware.RequireAuth(d.Tokens), readRL, d.Match.MatchMine)
	}

	// B 端企业工作台（KYB + Pre-Moderation）
	v1.POST("/uploads/license", middleware.RequireAuth(d.Tokens), writeRL, d.Employer.UploadLicense)

	employerGroup := v1.Group("/employer")
	employerGroup.Use(middleware.RequireAuth(d.Tokens))
	{
		employerGroup.GET("/company", d.Employer.GetMyCompany)
		employerGroup.POST("/company", writeRL, d.Employer.SubmitCompanyKYB)
		employerGroup.PUT("/company", writeRL, d.Employer.UpdateCompanyKYB)

		employerJobs := employerGroup.Group("/jobs")
		employerJobs.Use(requireApprovedCompany)
		{
			employerJobs.GET("", d.Employer.ListJobs)
			employerJobs.POST("", writeRL, d.Employer.CreateJob)
			employerJobs.PUT("/:id", writeRL, d.Employer.UpdateJob)
			employerJobs.POST("/:id/submit", writeRL, d.Employer.SubmitJob)
			employerJobs.POST("/:id/close", writeRL, d.Employer.CloseJob)
		}
	}

	// Admin / Reviewer 审核后台
	adminGroup := v1.Group("/admin")
	adminGroup.Use(middleware.RequireAuth(d.Tokens), middleware.RequireRole(domain.RoleAdmin, domain.RoleReviewer))
	{
		adminGroup.GET("/reviews/companies", d.Admin.ListCompaniesForReview)
		adminGroup.POST("/reviews/companies/:id/approve", d.Admin.ApproveCompany)
		adminGroup.POST("/reviews/companies/:id/reject", d.Admin.RejectCompany)
		adminGroup.POST("/reviews/companies/:id/suspend", middleware.RequireRole(domain.RoleAdmin), d.Admin.SuspendCompany)

		adminGroup.GET("/reviews/jobs", d.Admin.ListJobsForReview)
		adminGroup.POST("/reviews/jobs/:id/approve", d.Admin.ApproveJob)
		adminGroup.POST("/reviews/jobs/:id/reject", d.Admin.RejectJob)

		adminGroup.GET("/audit-logs", d.Admin.ListAuditLogs)

		adminGroup.GET("/feedbacks/pending", d.Admin.ListPendingFeedbacks)
		adminGroup.POST("/feedbacks/:id/review", d.Admin.ReviewFeedback)

		// 系统参数配置与用户权限管理（仅限超级管理员 admin）
		superAdmin := adminGroup.Group("")
		superAdmin.Use(middleware.RequireRole(domain.RoleAdmin))
		{
			superAdmin.GET("/settings", d.Settings.AdminListSettings)
			superAdmin.PUT("/settings/:key", d.Settings.AdminUpdateSetting)
			superAdmin.GET("/users", d.Settings.AdminListUsers)
			superAdmin.PATCH("/users/:id", d.Settings.AdminUpdateUser)
		}
	}

	return r
}
