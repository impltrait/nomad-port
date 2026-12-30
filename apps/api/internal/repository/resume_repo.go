package repository

import (
	"context"

	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/platform/postgres"
)

type ResumeRepository struct {
	writer *sqlcgen.Queries
	reader *sqlcgen.Queries
}

func NewResumeRepository(pools *postgres.Pools) *ResumeRepository {
	return &ResumeRepository{
		writer: sqlcgen.New(pools.Writer),
		reader: sqlcgen.New(pools.Reader),
	}
}

func (r *ResumeRepository) Upsert(ctx context.Context, p sqlcgen.ResumeProfile) (sqlcgen.ResumeProfile, error) {
	return r.writer.UpsertResumeProfile(ctx, p)
}

func (r *ResumeRepository) GetByUser(ctx context.Context, userID int64) (sqlcgen.ResumeProfile, error) {
	return r.reader.GetResumeProfileByUser(ctx, userID)
}
