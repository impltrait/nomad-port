package queue

import (
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
)

const (
	TypeRevalidateISR      = "job:revalidate_isr"
	TypeRecalcTrustScore   = "company:recalc_trust"
	TypeNotifySubscribers  = "job:notify_subscribers"
	TypeNotifyReviewResult = "review:notify_result"
	TypeComputeEmbedding   = "job:compute_embedding"
	TypeExpireStaleJobs    = "job:expire_stale"
)

type NotifyReviewResultPayload struct {
	UserID     int64  `json:"user_id"`
	TargetType string `json:"target_type"` // company | job
	TargetID   int64  `json:"target_id"`
	Title      string `json:"title"`
	Action     string `json:"action"` // approve | reject | suspend
	Reason     string `json:"reason"`
}

type RevalidateISRPayload struct {
	Paths []string `json:"paths"`
}

type RecalcTrustPayload struct {
	CompanyID int64 `json:"company_id"`
}

type NotifySubscribersPayload struct {
	JobID    int64  `json:"job_id"`
	Slug     string `json:"slug"`
	Title    string `json:"title"`
	Category string `json:"category"`
	WorkMode string `json:"work_mode"`
}

type ComputeEmbeddingPayload struct {
	JobID int64 `json:"job_id"`
}

type Enqueuer struct {
	client *asynq.Client
}

func NewEnqueuer(redisAddr, redisPassword string, redisDB int) *Enqueuer {
	return &Enqueuer{
		client: asynq.NewClient(asynq.RedisClientOpt{
			Addr:     redisAddr,
			Password: redisPassword,
			DB:       redisDB,
		}),
	}
}

func (e *Enqueuer) Close() {
	if e != nil && e.client != nil {
		_ = e.client.Close()
	}
}

func (e *Enqueuer) EnqueueRevalidateISR(paths []string) error {
	if e == nil || e.client == nil || len(paths) == 0 {
		return nil
	}
	b, err := json.Marshal(RevalidateISRPayload{Paths: paths})
	if err != nil {
		return err
	}
	_, err = e.client.Enqueue(asynq.NewTask(TypeRevalidateISR, b), asynq.MaxRetry(3))
	return err
}

func (e *Enqueuer) EnqueueRecalcTrust(companyID int64) error {
	if e == nil || e.client == nil {
		return nil
	}
	b, err := json.Marshal(RecalcTrustPayload{CompanyID: companyID})
	if err != nil {
		return err
	}
	_, err = e.client.Enqueue(asynq.NewTask(TypeRecalcTrustScore, b), asynq.MaxRetry(3))
	return err
}

func (e *Enqueuer) EnqueueNotifySubscribers(payload NotifySubscribersPayload) error {
	if e == nil || e.client == nil {
		return nil
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = e.client.Enqueue(asynq.NewTask(TypeNotifySubscribers, b), asynq.MaxRetry(3))
	return err
}

func (e *Enqueuer) EnqueueNotifyReviewResult(payload NotifyReviewResultPayload) error {
	if e == nil || e.client == nil || payload.UserID <= 0 {
		return nil
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = e.client.Enqueue(asynq.NewTask(TypeNotifyReviewResult, b), asynq.MaxRetry(3))
	return err
}

func (e *Enqueuer) EnqueueComputeEmbedding(jobID int64) error {
	if e == nil || e.client == nil {
		return nil
	}
	b, err := json.Marshal(ComputeEmbeddingPayload{JobID: jobID})
	if err != nil {
		return err
	}
	task := asynq.NewTask(TypeComputeEmbedding, b)
	if _, err := e.client.Enqueue(task, asynq.MaxRetry(2)); err != nil {
		return fmt.Errorf("enqueue embedding: %w", err)
	}
	return nil
}
