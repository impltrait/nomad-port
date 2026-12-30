package repository

import (
	"context"

	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/platform/postgres"
)

type JobRepository struct {
	writer *sqlcgen.Queries
	reader *sqlcgen.Queries
}

func NewJobRepository(pools *postgres.Pools) *JobRepository {
	return &JobRepository{
		writer: sqlcgen.New(pools.Writer),
		reader: sqlcgen.New(pools.Reader),
	}
}

func (r *JobRepository) Create(ctx context.Context, arg sqlcgen.CreateJobParams) (sqlcgen.Job, error) {
	return r.writer.CreateJob(ctx, arg)
}

func (r *JobRepository) GetByID(ctx context.Context, id int64) (sqlcgen.Job, error) {
	return r.reader.GetJobByID(ctx, id)
}

func (r *JobRepository) GetPublishedBySlug(ctx context.Context, slug string) (sqlcgen.JobDetailRow, error) {
	return r.reader.GetPublishedJobBySlug(ctx, slug)
}

func (r *JobRepository) ListPublished(ctx context.Context, arg sqlcgen.ListPublishedJobsParams) ([]sqlcgen.JobListItemRow, error) {
	return r.reader.ListPublishedJobs(ctx, arg)
}

func (r *JobRepository) CountPublished(ctx context.Context, arg sqlcgen.ListPublishedJobsParams) (int64, error) {
	return r.reader.CountPublishedJobs(ctx, arg)
}

func (r *JobRepository) GetCategoryCounts(ctx context.Context) ([]sqlcgen.FacetCount, error) {
	return r.reader.GetCategoryCounts(ctx)
}

func (r *JobRepository) GetWorkModeCounts(ctx context.Context) ([]sqlcgen.FacetCount, error) {
	return r.reader.GetWorkModeCounts(ctx)
}

func (r *JobRepository) GetTopTags(ctx context.Context, limit int32) ([]sqlcgen.FacetCount, error) {
	return r.reader.GetTopTags(ctx, limit)
}

func (r *JobRepository) ListPending(ctx context.Context, limit, offset int32) ([]sqlcgen.PendingJobRow, error) {
	return r.reader.ListPendingJobs(ctx, limit, offset)
}

func (r *JobRepository) Review(ctx context.Context, id int64, status, note string) (sqlcgen.ReviewJobRow, error) {
	return r.writer.ReviewJob(ctx, id, status, note)
}

func (r *JobRepository) RecalcFeedbackCounters(ctx context.Context, jobID int64) error {
	return r.writer.RecalcJobFeedbackCounters(ctx, jobID)
}

func (r *JobRepository) ExpireStale(ctx context.Context) (int64, error) {
	return r.writer.ExpireStaleJobs(ctx)
}
