package service

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/repository"
)

type FeedbackService struct {
	feedbacks *repository.FeedbackRepository
	jobs      *repository.JobRepository
}

func NewFeedbackService(feedbacks *repository.FeedbackRepository, jobs *repository.JobRepository) *FeedbackService {
	return &FeedbackService{
		feedbacks: feedbacks,
		jobs:      jobs,
	}
}

type CreateFeedbackInput struct {
	FeedbackType string   `json:"feedback_type"`
	Comment      string   `json:"comment"`
	EvidenceUrls []string `json:"evidence_urls"`
}

func (s *FeedbackService) Submit(ctx context.Context, jobID, userID int64, in CreateFeedbackInput) (sqlcgen.JobFeedback, error) {
	if !domain.ValidFeedbackTypes[in.FeedbackType] {
		return sqlcgen.JobFeedback{}, domain.NewAppError(http.StatusBadRequest, "INVALID_FEEDBACK_TYPE", "不支持的反馈类型")
	}
	comment := strings.TrimSpace(in.Comment)
	if len(comment) < 5 {
		return sqlcgen.JobFeedback{}, domain.NewAppError(http.StatusBadRequest, "INVALID_COMMENT", "请填写至少 5 个字的真实经历说明")
	}
	job, err := s.jobs.GetByID(ctx, jobID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlcgen.JobFeedback{}, domain.ErrNotFound
		}
		return sqlcgen.JobFeedback{}, err
	}

	validUrls := make([]string, 0, len(in.EvidenceUrls))
	for _, u := range in.EvidenceUrls {
		if domain.IsValidHTTPURL(u) && len(validUrls) < 5 {
			validUrls = append(validUrls, strings.TrimSpace(u))
		}
	}

	fb, err := s.feedbacks.Create(ctx, sqlcgen.CreateFeedbackParams{
		JobID:          job.ID,
		CompanyID:      job.CompanyID,
		ReporterUserID: userID,
		FeedbackType:   in.FeedbackType,
		Comment:        comment,
		EvidenceUrls:   validUrls,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return sqlcgen.JobFeedback{}, domain.NewAppError(http.StatusConflict, "DUPLICATE_FEEDBACK", "你已对该岗位提交过同类型反馈")
		}
		return sqlcgen.JobFeedback{}, err
	}
	return fb, nil
}

type FeedbackPublicList struct {
	Summary []sqlcgen.FacetCount           `json:"summary"`
	Items   []sqlcgen.ConfirmedFeedbackRow `json:"items"`
}

func (s *FeedbackService) ListByJob(ctx context.Context, jobID int64) (FeedbackPublicList, error) {
	summary, err := s.feedbacks.GetSummaryByJob(ctx, jobID)
	if err != nil {
		return FeedbackPublicList{}, err
	}
	items, err := s.feedbacks.ListConfirmedByJob(ctx, jobID, 30)
	if err != nil {
		return FeedbackPublicList{}, err
	}
	return FeedbackPublicList{Summary: summary, Items: items}, nil
}
