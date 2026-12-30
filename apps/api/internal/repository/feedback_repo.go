package repository

import (
	"context"

	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/platform/postgres"
)

type FeedbackRepository struct {
	writer *sqlcgen.Queries
	reader *sqlcgen.Queries
}

func NewFeedbackRepository(pools *postgres.Pools) *FeedbackRepository {
	return &FeedbackRepository{
		writer: sqlcgen.New(pools.Writer),
		reader: sqlcgen.New(pools.Reader),
	}
}

func (r *FeedbackRepository) Create(ctx context.Context, arg sqlcgen.CreateFeedbackParams) (sqlcgen.JobFeedback, error) {
	return r.writer.CreateFeedback(ctx, arg)
}

func (r *FeedbackRepository) GetByID(ctx context.Context, id int64) (sqlcgen.JobFeedback, error) {
	return r.reader.GetFeedbackByID(ctx, id)
}

func (r *FeedbackRepository) ListConfirmedByJob(ctx context.Context, jobID int64, limit int32) ([]sqlcgen.ConfirmedFeedbackRow, error) {
	return r.reader.ListConfirmedFeedbacksByJob(ctx, jobID, limit)
}

func (r *FeedbackRepository) GetSummaryByJob(ctx context.Context, jobID int64) ([]sqlcgen.FacetCount, error) {
	return r.reader.GetFeedbackSummaryByJob(ctx, jobID)
}

func (r *FeedbackRepository) ListPending(ctx context.Context, limit, offset int32) ([]sqlcgen.PendingFeedbackRow, error) {
	return r.reader.ListPendingFeedbacks(ctx, limit, offset)
}

func (r *FeedbackRepository) Review(ctx context.Context, id int64, status string, reviewerID int64, note string) (sqlcgen.ReviewFeedbackRow, error) {
	return r.writer.ReviewFeedback(ctx, id, status, reviewerID, note)
}

func (r *FeedbackRepository) GetCompanyStats(ctx context.Context, companyID int64) (sqlcgen.CompanyFeedbackStats, error) {
	return r.reader.GetCompanyFeedbackStats(ctx, companyID)
}
