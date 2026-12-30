package repository

import (
	"context"

	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/platform/postgres"
)

type SubscriptionRepository struct {
	writer *sqlcgen.Queries
	reader *sqlcgen.Queries
}

func NewSubscriptionRepository(pools *postgres.Pools) *SubscriptionRepository {
	return &SubscriptionRepository{
		writer: sqlcgen.New(pools.Writer),
		reader: sqlcgen.New(pools.Reader),
	}
}

func (r *SubscriptionRepository) Upsert(ctx context.Context, arg sqlcgen.UpsertSubscriptionParams) (sqlcgen.JobSubscription, error) {
	return r.writer.UpsertSubscription(ctx, arg)
}

func (r *SubscriptionRepository) ListByUser(ctx context.Context, userID int64) ([]sqlcgen.JobSubscription, error) {
	return r.reader.ListSubscriptionsByUser(ctx, userID)
}

func (r *SubscriptionRepository) Toggle(ctx context.Context, id, userID int64, isActive bool) (sqlcgen.JobSubscription, error) {
	return r.writer.ToggleSubscription(ctx, id, userID, isActive)
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id, userID int64) error {
	return r.writer.DeleteSubscription(ctx, id, userID)
}

func (r *SubscriptionRepository) FindMatching(ctx context.Context, category, workMode string, tags []string) ([]sqlcgen.JobSubscription, error) {
	return r.reader.FindMatchingSubscriptions(ctx, category, workMode, tags)
}
