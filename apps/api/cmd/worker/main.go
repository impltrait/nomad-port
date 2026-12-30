package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hibiken/asynq"
	"github.com/nomad-port/api/internal/config"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/platform/postgres"
	"github.com/nomad-port/api/internal/platform/queue"
	"github.com/nomad-port/api/internal/repository"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("worker_config_failed", "err", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pools, err := postgres.NewPools(ctx, cfg)
	if err != nil {
		slog.Error("worker_postgres_failed", "err", err)
		os.Exit(1)
	}
	defer pools.Close()

	companyRepo := repository.NewCompanyRepository(pools)
	jobRepo := repository.NewJobRepository(pools)
	feedbackRepo := repository.NewFeedbackRepository(pools)
	subRepo := repository.NewSubscriptionRepository(pools)

	srv := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     cfg.RedisAddr,
			Password: cfg.RedisPassword,
			DB:       cfg.RedisDB,
		},
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				"critical": 6,
				"default":  3,
				"low":      1,
			},
		},
	)

	mux := asynq.NewServeMux()
	httpClient := &http.Client{Timeout: 8 * time.Second}

	// 1. 触发 Next.js ISR 按需页面刷新
	mux.HandleFunc(queue.TypeRevalidateISR, func(ctx context.Context, t *asynq.Task) error {
		var p queue.RevalidateISRPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("unmarshal revalidate payload: %w", err)
		}
		body, _ := json.Marshal(map[string]any{
			"secret": cfg.RevalidateSecret,
			"paths":  p.Paths,
		})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.WebRevalidateURL, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := httpClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 300 {
			return fmt.Errorf("revalidate webhook returned status %d", resp.StatusCode)
		}
		slog.Info("isr_revalidated", "paths", p.Paths)
		return nil
	})

	// 2. 重算企业信任分（工商状态 + 外包标记 + 众包真实/踩雷反馈）
	mux.HandleFunc(queue.TypeRecalcTrustScore, func(ctx context.Context, t *asynq.Task) error {
		var p queue.RecalcTrustPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return err
		}
		company, err := companyRepo.GetByID(ctx, p.CompanyID)
		if err != nil {
			return err
		}
		stats, err := feedbackRepo.GetCompanyStats(ctx, p.CompanyID)
		if err != nil {
			return err
		}
		score := domain.ComputeTrustScore(company.VerifyStatus, company.IsOutsourcingAgency, stats.RealCount, stats.RiskCount)
		if err := companyRepo.UpdateTrustScore(ctx, p.CompanyID, score); err != nil {
			return err
		}
		slog.Info("company_trust_recalculated", "company_id", p.CompanyID, "trust_score", score)
		return nil
	})

	// 3. 新岗发布异步推送（查库匹配订阅者并推送企微 Webhook / 预留服务号与邮件）
	mux.HandleFunc(queue.TypeNotifySubscribers, func(ctx context.Context, t *asynq.Task) error {
		var p queue.NotifySubscribersPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return err
		}
		job, err := jobRepo.GetByID(ctx, p.JobID)
		if err != nil {
			return err
		}
		subs, err := subRepo.FindMatching(ctx, job.Category, job.WorkMode, job.Tags)
		if err != nil {
			return err
		}
		wecomSent := 0
		for _, sub := range subs {
			if sub.Channel == "wecom" {
				md := fmt.Sprintf("**[远程集] 新严选岗位上线**\n> 岗位：%s\n> 模式：%s | 分类：%s\n> 薪资：%s %d-%d/%s",
					job.Title, job.WorkMode, job.Category, job.SalaryCurrency, job.SalaryMin, job.SalaryMax, job.SalaryPeriod)
				payload, _ := json.Marshal(map[string]any{
					"msgtype":  "markdown",
					"markdown": map[string]string{"content": md},
				})
				req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, sub.Target, bytes.NewReader(payload))
				if reqErr == nil {
					req.Header.Set("Content-Type", "application/json")
					if resp, doErr := httpClient.Do(req); doErr == nil {
						_ = resp.Body.Close()
						if resp.StatusCode < 300 {
							wecomSent++
						}
					}
				}
			}
		}
		slog.Info("notify_subscribers_dispatched",
			"job_id", p.JobID,
			"matched_count", len(subs),
			"wecom_sent", wecomSent,
		)
		return nil
	})

	// 3.5 审核结果异步通知（站内信/邮件/微信模板消息钩子）
	mux.HandleFunc(queue.TypeNotifyReviewResult, func(ctx context.Context, t *asynq.Task) error {
		var p queue.NotifyReviewResultPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return err
		}
		slog.Info("review_result_notified",
			"user_id", p.UserID,
			"target_type", p.TargetType,
			"target_id", p.TargetID,
			"title", p.Title,
			"action", p.Action,
			"reason", p.Reason,
		)
		return nil
	})

	// 4. 岗位 AI 向量化任务钩子（预留 pgvector embedding 写入）
	mux.HandleFunc(queue.TypeComputeEmbedding, func(ctx context.Context, t *asynq.Task) error {
		var p queue.ComputeEmbeddingPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return err
		}
		slog.Info("job_embedding_queued", "job_id", p.JobID)
		return nil
	})

	// 5. 定时清理过期岗位
	mux.HandleFunc(queue.TypeExpireStaleJobs, func(ctx context.Context, t *asynq.Task) error {
		n, err := jobRepo.ExpireStale(ctx)
		if err != nil {
			return err
		}
		slog.Info("stale_jobs_expired", "count", n)
		return nil
	})

	scheduler := asynq.NewScheduler(
		asynq.RedisClientOpt{
			Addr:     cfg.RedisAddr,
			Password: cfg.RedisPassword,
			DB:       cfg.RedisDB,
		},
		nil,
	)
	if _, err := scheduler.Register("0 * * * *", asynq.NewTask(queue.TypeExpireStaleJobs, nil)); err != nil {
		slog.Error("register_scheduler_failed", "err", err)
		os.Exit(1)
	}

	go func() {
		if err := scheduler.Run(); err != nil {
			slog.Error("scheduler_error", "err", err)
		}
	}()

	go func() {
		slog.Info("asynq_worker_started")
		if err := srv.Run(mux); err != nil {
			slog.Error("worker_run_failed", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	slog.Info("asynq_worker_shutting_down")
	scheduler.Shutdown()
	srv.Shutdown()
}
