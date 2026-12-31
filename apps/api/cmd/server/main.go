package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nomad-port/api/internal/config"
	"github.com/nomad-port/api/internal/handler"
	"github.com/nomad-port/api/internal/platform/auth"
	"github.com/nomad-port/api/internal/platform/cache"
	"github.com/nomad-port/api/internal/platform/captcha"
	"github.com/nomad-port/api/internal/platform/postgres"
	"github.com/nomad-port/api/internal/platform/queue"
	redisplat "github.com/nomad-port/api/internal/platform/redis"
	"github.com/nomad-port/api/internal/repository"
	"github.com/nomad-port/api/internal/service"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("load_config_failed", "err", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pools, err := postgres.NewPools(ctx, cfg)
	if err != nil {
		slog.Error("postgres_init_failed", "err", err)
		os.Exit(1)
	}
	defer pools.Close()

	rdb, err := redisplat.NewClient(ctx, cfg)
	if err != nil {
		slog.Warn("redis_init_degraded", "err", err)
		rdb = nil
	} else {
		defer rdb.Close()
	}

	mlCache, err := cache.NewMultiLevel(cfg.L2CacheMaxCost, cfg.L2CacheDefaultTTL, rdb)
	if err != nil {
		slog.Error("cache_init_failed", "err", err)
		os.Exit(1)
	}
	defer mlCache.Close()

	var limiter *redisplat.RateLimiter
	var enqueuer *queue.Enqueuer
	if rdb != nil {
		limiter = redisplat.NewRateLimiter(rdb)
		enqueuer = queue.NewEnqueuer(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
		defer enqueuer.Close()
	}

	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)
	captchaMgr := captcha.NewManager(rdb, 5*time.Minute)

	// Repositories
	userRepo := repository.NewUserRepository(pools)
	companyRepo := repository.NewCompanyRepository(pools)
	jobRepo := repository.NewJobRepository(pools)
	feedbackRepo := repository.NewFeedbackRepository(pools)
	employerRepo := repository.NewEmployerRepository(pools)
	subRepo := repository.NewSubscriptionRepository(pools)
	orderRepo := repository.NewOrderRepository(pools)
	resumeRepo := repository.NewResumeRepository(pools)

	// Services
	authSvc := service.NewAuthService(userRepo, employerRepo, tokens, captchaMgr)
	companySvc := service.NewCompanyService(companyRepo, jobRepo, mlCache)
	jobSvc := service.NewJobService(jobRepo, companyRepo, feedbackRepo, mlCache, enqueuer)
	feedbackSvc := service.NewFeedbackService(feedbackRepo, jobRepo)
	employerSvc := service.NewEmployerService(employerRepo, mlCache, enqueuer)
	adminSvc := service.NewAdminService(employerRepo, jobRepo, companyRepo, feedbackRepo, mlCache, enqueuer)
	subSvc := service.NewSubscriptionService(subRepo)
	orderSvc := service.NewOrderService(orderRepo, jobRepo, mlCache, enqueuer, cfg.Env)
	matchSvc := service.NewMatchService(resumeRepo, jobRepo)

	// Router
	router := handler.NewRouter(handler.RouterDeps{
		Config:        cfg,
		Pools:         pools,
		RateLimiter:   limiter,
		Tokens:        tokens,
		CompanyLookup: employerRepo,
		Auth:          handler.NewAuthHandler(authSvc),
		Jobs:          handler.NewJobHandler(jobSvc),
		Companies:     handler.NewCompanyHandler(companySvc),
		Feedbacks:     handler.NewFeedbackHandler(feedbackSvc),
		Employer:      handler.NewEmployerHandler(employerSvc),
		Admin:         handler.NewAdminHandler(adminSvc),
		Settings:      handler.NewSettingsHandler(pools),
		PRDv1:         handler.NewPRDv1Handler(employerRepo),
		Subscriptions: handler.NewSubscriptionHandler(subSvc),
		Orders:        handler.NewOrderHandler(orderSvc),
		Match:         handler.NewMatchHandler(matchSvc),
	})

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		slog.Info("api_server_started", "addr", cfg.HTTPAddr, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("api_server_failed", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	slog.Info("api_server_shutting_down")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("api_server_shutdown_error", "err", err)
	}
}
