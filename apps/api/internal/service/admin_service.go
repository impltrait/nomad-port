package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/platform/cache"
	"github.com/nomad-port/api/internal/platform/queue"
	"github.com/nomad-port/api/internal/repository"
)

type AdminService struct {
	employer  *repository.EmployerRepository
	jobs      *repository.JobRepository
	companies *repository.CompanyRepository
	feedbacks *repository.FeedbackRepository
	cache     *cache.MultiLevel
	enqueuer  *queue.Enqueuer
}

func NewAdminService(
	employer *repository.EmployerRepository,
	jobs *repository.JobRepository,
	companies *repository.CompanyRepository,
	feedbacks *repository.FeedbackRepository,
	cache *cache.MultiLevel,
	enqueuer *queue.Enqueuer,
) *AdminService {
	return &AdminService{
		employer:  employer,
		jobs:      jobs,
		companies: companies,
		feedbacks: feedbacks,
		cache:     cache,
		enqueuer:  enqueuer,
	}
}

func (s *AdminService) ListCompaniesForReview(ctx context.Context, status string) ([]sqlcgen.Company, error) {
	var st *string
	if status != "" && status != "all" {
		st = &status
	}
	return s.employer.ListCompaniesForReview(ctx, st, 100, 0)
}

func (s *AdminService) ApproveCompany(ctx context.Context, companyID, operatorID int64, isOutsourcing bool) (sqlcgen.Company, error) {
	existing, err := s.employer.GetCompanyByID(ctx, companyID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlcgen.Company{}, domain.ErrNotFound
		}
		return sqlcgen.Company{}, err
	}
	stats, _ := s.feedbacks.GetCompanyStats(ctx, companyID)
	score := domain.ComputeTrustScore(domain.CompanyStatusApproved, isOutsourcing, stats.RealCount, stats.RiskCount)

	updated, _, err := s.employer.ModerateCompanyTx(
		ctx, companyID, domain.CompanyStatusApproved, "", operatorID, score, isOutsourcing,
		false, "approve", existing.VerifyStatus, []byte("{}"),
	)
	if err != nil {
		return sqlcgen.Company{}, err
	}
	if s.enqueuer != nil {
		_ = s.enqueuer.EnqueueRevalidateISR([]string{"/companies", "/companies/" + updated.Slug})
		if updated.OwnerUserID != nil {
			_ = s.enqueuer.EnqueueNotifyReviewResult(queue.NotifyReviewResultPayload{
				UserID:     *updated.OwnerUserID,
				TargetType: "company",
				TargetID:   updated.ID,
				Title:      updated.Name,
				Action:     "approve",
			})
		}
	}
	return updated, nil
}

func (s *AdminService) RejectCompany(ctx context.Context, companyID, operatorID int64, reason string) (sqlcgen.Company, error) {
	reason = strings.TrimSpace(reason)
	if len(reason) < 3 {
		return sqlcgen.Company{}, domain.NewAppError(http.StatusBadRequest, "REASON_REQUIRED", "驳回企业认证必须填写明确原因（至少 3 个字）")
	}
	existing, err := s.employer.GetCompanyByID(ctx, companyID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlcgen.Company{}, domain.ErrNotFound
		}
		return sqlcgen.Company{}, err
	}
	stats, _ := s.feedbacks.GetCompanyStats(ctx, companyID)
	score := domain.ComputeTrustScore(domain.CompanyStatusRejected, existing.IsOutsourcingAgency, stats.RealCount, stats.RiskCount)

	updated, _, err := s.employer.ModerateCompanyTx(
		ctx, companyID, domain.CompanyStatusRejected, reason, operatorID, score, existing.IsOutsourcingAgency,
		false, "reject", existing.VerifyStatus, []byte("{}"),
	)
	if err != nil {
		return sqlcgen.Company{}, err
	}
	if s.enqueuer != nil && updated.OwnerUserID != nil {
		_ = s.enqueuer.EnqueueNotifyReviewResult(queue.NotifyReviewResultPayload{
			UserID:     *updated.OwnerUserID,
			TargetType: "company",
			TargetID:   updated.ID,
			Title:      updated.Name,
			Action:     "reject",
			Reason:     reason,
		})
	}
	return updated, nil
}

type SuspendCompanyResult struct {
	Company         sqlcgen.Company `json:"company"`
	ClosedJobsCount int             `json:"closed_jobs_count"`
}

func (s *AdminService) SuspendCompany(ctx context.Context, companyID, operatorID int64, reason string) (SuspendCompanyResult, error) {
	reason = strings.TrimSpace(reason)
	if len(reason) < 3 {
		return SuspendCompanyResult{}, domain.NewAppError(http.StatusBadRequest, "REASON_REQUIRED", "封禁企业必须填写明确原因（至少 3 个字）")
	}
	existing, err := s.employer.GetCompanyByID(ctx, companyID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SuspendCompanyResult{}, domain.ErrNotFound
		}
		return SuspendCompanyResult{}, err
	}

	meta, _ := json.Marshal(map[string]any{"cascade_close_jobs": true})
	updated, closedSlugs, err := s.employer.ModerateCompanyTx(
		ctx, companyID, domain.CompanyStatusSuspended, reason, operatorID, 5, existing.IsOutsourcingAgency,
		true, "suspend", existing.VerifyStatus, meta,
	)
	if err != nil {
		return SuspendCompanyResult{}, err
	}
	if existing.Uscc != nil && *existing.Uscc != "" {
		_ = s.employer.BlacklistUSCC(ctx, *existing.Uscc, reason, operatorID)
	}

	s.cache.BumpNamespace(ctx, jobListNamespace)
	delKeys := make([]string, 0, len(closedSlugs)+1)
	delKeys = append(delKeys, jobMetaCacheKey)
	isrPaths := make([]string, 0, len(closedSlugs)+3)
	isrPaths = append(isrPaths, "/", "/companies", "/companies/"+updated.Slug)
	for _, slug := range closedSlugs {
		delKeys = append(delKeys, "jobs:detail:"+slug)
		isrPaths = append(isrPaths, "/jobs/"+slug)
	}
	s.cache.Delete(ctx, delKeys...)

	if s.enqueuer != nil {
		_ = s.enqueuer.EnqueueRevalidateISR(isrPaths)
		if updated.OwnerUserID != nil {
			_ = s.enqueuer.EnqueueNotifyReviewResult(queue.NotifyReviewResultPayload{
				UserID:     *updated.OwnerUserID,
				TargetType: "company",
				TargetID:   updated.ID,
				Title:      updated.Name,
				Action:     "suspend",
				Reason:     reason,
			})
		}
	}

	return SuspendCompanyResult{Company: updated, ClosedJobsCount: len(closedSlugs)}, nil
}

func (s *AdminService) ListJobsForReview(ctx context.Context, status string) ([]sqlcgen.JobReviewQueueRow, error) {
	var st *string
	if status != "" && status != "all" {
		st = &status
	}
	return s.employer.ListJobsForReview(ctx, st, 100, 0)
}

func (s *AdminService) ApproveJob(ctx context.Context, jobID, operatorID int64) (sqlcgen.Job, error) {
	existing, err := s.employer.GetJobByID(ctx, jobID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlcgen.Job{}, domain.ErrNotFound
		}
		return sqlcgen.Job{}, err
	}
	company, err := s.employer.GetCompanyByID(ctx, existing.CompanyID)
	if err != nil {
		return sqlcgen.Job{}, err
	}
	if company.VerifyStatus != domain.CompanyStatusApproved {
		return sqlcgen.Job{}, domain.NewAppError(http.StatusBadRequest, "COMPANY_NOT_APPROVED", "所属企业当前未处于官方认证通过状态，禁止放行岗位")
	}

	job, err := s.employer.ModerateJobTx(
		ctx, jobID, domain.JobStatusPublished, "", operatorID, "approve", existing.Status, []byte("{}"),
	)
	if err != nil {
		return sqlcgen.Job{}, err
	}

	s.cache.BumpNamespace(ctx, jobListNamespace)
	s.cache.Delete(ctx, jobMetaCacheKey, "jobs:detail:"+job.Slug)
	if s.enqueuer != nil {
		_ = s.enqueuer.EnqueueRevalidateISR([]string{"/", "/jobs/" + job.Slug, "/remote/" + job.Category})
		_ = s.enqueuer.EnqueueComputeEmbedding(job.ID)
		_ = s.enqueuer.EnqueueNotifySubscribers(queue.NotifySubscribersPayload{
			JobID:    job.ID,
			Slug:     job.Slug,
			Title:    job.Title,
			Category: job.Category,
			WorkMode: job.WorkMode,
		})
		if job.PostedByUserID != nil {
			_ = s.enqueuer.EnqueueNotifyReviewResult(queue.NotifyReviewResultPayload{
				UserID:     *job.PostedByUserID,
				TargetType: "job",
				TargetID:   job.ID,
				Title:      job.Title,
				Action:     "approve",
			})
		}
	}
	return job, nil
}

func (s *AdminService) RejectJob(ctx context.Context, jobID, operatorID int64, reason string) (sqlcgen.Job, error) {
	reason = strings.TrimSpace(reason)
	if len(reason) < 3 {
		return sqlcgen.Job{}, domain.NewAppError(http.StatusBadRequest, "REASON_REQUIRED", "驳回岗位必须填写明确原因（至少 3 个字）")
	}
	existing, err := s.employer.GetJobByID(ctx, jobID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlcgen.Job{}, domain.ErrNotFound
		}
		return sqlcgen.Job{}, err
	}
	job, err := s.employer.ModerateJobTx(
		ctx, jobID, domain.JobStatusRejected, reason, operatorID, "reject", existing.Status, []byte("{}"),
	)
	if err != nil {
		return sqlcgen.Job{}, err
	}

	if existing.Status == domain.JobStatusPublished {
		s.cache.BumpNamespace(ctx, jobListNamespace)
		s.cache.Delete(ctx, jobMetaCacheKey, "jobs:detail:"+job.Slug)
		if s.enqueuer != nil {
			_ = s.enqueuer.EnqueueRevalidateISR([]string{"/", "/jobs/" + job.Slug, "/remote/" + job.Category})
		}
	}
	if s.enqueuer != nil && job.PostedByUserID != nil {
		_ = s.enqueuer.EnqueueNotifyReviewResult(queue.NotifyReviewResultPayload{
			UserID:     *job.PostedByUserID,
			TargetType: "job",
			TargetID:   job.ID,
			Title:      job.Title,
			Action:     "reject",
			Reason:     reason,
		})
	}
	return job, nil
}

func (s *AdminService) ListAuditLogs(ctx context.Context, targetType string) ([]sqlcgen.AuditLog, error) {
	var tt *string
	if targetType != "" && targetType != "all" {
		tt = &targetType
	}
	return s.employer.ListAuditLogs(ctx, tt, 100, 0)
}

func (s *AdminService) ListPendingFeedbacks(ctx context.Context) ([]sqlcgen.PendingFeedbackRow, error) {
	return s.feedbacks.ListPending(ctx, 50, 0)
}

func (s *AdminService) ReviewFeedback(ctx context.Context, feedbackID, reviewerID int64, status, note string) (sqlcgen.ReviewFeedbackRow, error) {
	if !domain.ValidFeedbackReviewStatuses[status] {
		return sqlcgen.ReviewFeedbackRow{}, domain.NewAppError(http.StatusBadRequest, "INVALID_STATUS", "无效的反馈审核状态")
	}
	row, err := s.feedbacks.Review(ctx, feedbackID, status, reviewerID, note)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlcgen.ReviewFeedbackRow{}, domain.ErrNotFound
		}
		return sqlcgen.ReviewFeedbackRow{}, err
	}
	action := "confirm"
	if status == "dismissed" {
		action = "dismiss"
	}
	_ = s.employer.InsertAuditLog(ctx, sqlcgen.InsertAuditLogParams{
		OperatorID: reviewerID,
		TargetType: "feedback",
		TargetID:   feedbackID,
		Action:     action,
		FromStatus: "pending",
		ToStatus:   status,
		Reason:     note,
	})
	_ = s.jobs.RecalcFeedbackCounters(ctx, row.JobID)
	if job, err := s.jobs.GetByID(ctx, row.JobID); err == nil {
		s.cache.Delete(ctx, "jobs:detail:"+job.Slug)
		s.cache.BumpNamespace(ctx, jobListNamespace)
		if s.enqueuer != nil {
			_ = s.enqueuer.EnqueueRevalidateISR([]string{"/", "/jobs/" + job.Slug})
		}
	}
	if s.enqueuer != nil {
		_ = s.enqueuer.EnqueueRecalcTrust(row.CompanyID)
	}
	return row, nil
}
