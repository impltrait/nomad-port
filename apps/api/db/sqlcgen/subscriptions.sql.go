package sqlcgen

import (
	"context"
	"time"
)

type JobSubscription struct {
	ID         int64     `json:"id"`
	UserID     *int64    `json:"user_id"`
	Channel    string    `json:"channel"`
	Target     string    `json:"target"`
	Categories []string  `json:"categories"`
	WorkModes  []string  `json:"work_modes"`
	Tags       []string  `json:"tags"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
}

type UpsertSubscriptionParams struct {
	UserID     *int64
	Channel    string
	Target     string
	Categories []string
	WorkModes  []string
	Tags       []string
}

func (q *Queries) UpsertSubscription(ctx context.Context, arg UpsertSubscriptionParams) (JobSubscription, error) {
	cats := nonNilSlice(arg.Categories)
	modes := nonNilSlice(arg.WorkModes)
	tags := nonNilSlice(arg.Tags)

	row := q.db.QueryRow(ctx, `
		INSERT INTO job_subscriptions (user_id, channel, target, categories, work_modes, tags, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, TRUE)
		ON CONFLICT (channel, LOWER(target))
		DO UPDATE SET
		    user_id = EXCLUDED.user_id,
		    categories = EXCLUDED.categories,
		    work_modes = EXCLUDED.work_modes,
		    tags = EXCLUDED.tags,
		    is_active = TRUE
		RETURNING id, user_id, channel, target, categories, work_modes, tags, is_active, created_at`,
		arg.UserID, arg.Channel, arg.Target, cats, modes, tags,
	)
	var s JobSubscription
	err := row.Scan(&s.ID, &s.UserID, &s.Channel, &s.Target, &s.Categories, &s.WorkModes, &s.Tags, &s.IsActive, &s.CreatedAt)
	s.Categories = nonNilSlice(s.Categories)
	s.WorkModes = nonNilSlice(s.WorkModes)
	s.Tags = nonNilSlice(s.Tags)
	return s, err
}

func (q *Queries) ListSubscriptionsByUser(ctx context.Context, userID int64) ([]JobSubscription, error) {
	rows, err := q.db.Query(ctx, `
		SELECT id, user_id, channel, target, categories, work_modes, tags, is_active, created_at
		FROM job_subscriptions
		WHERE user_id = $1
		ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []JobSubscription{}
	for rows.Next() {
		var s JobSubscription
		if err := rows.Scan(&s.ID, &s.UserID, &s.Channel, &s.Target, &s.Categories, &s.WorkModes, &s.Tags, &s.IsActive, &s.CreatedAt); err != nil {
			return nil, err
		}
		s.Categories = nonNilSlice(s.Categories)
		s.WorkModes = nonNilSlice(s.WorkModes)
		s.Tags = nonNilSlice(s.Tags)
		out = append(out, s)
	}
	return out, rows.Err()
}

func (q *Queries) ToggleSubscription(ctx context.Context, id, userID int64, isActive bool) (JobSubscription, error) {
	row := q.db.QueryRow(ctx, `
		UPDATE job_subscriptions
		SET is_active = $3
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, channel, target, categories, work_modes, tags, is_active, created_at`,
		id, userID, isActive,
	)
	var s JobSubscription
	err := row.Scan(&s.ID, &s.UserID, &s.Channel, &s.Target, &s.Categories, &s.WorkModes, &s.Tags, &s.IsActive, &s.CreatedAt)
	return s, err
}

func (q *Queries) DeleteSubscription(ctx context.Context, id, userID int64) error {
	_, err := q.db.Exec(ctx, `DELETE FROM job_subscriptions WHERE id = $1 AND user_id = $2`, id, userID)
	return err
}

func (q *Queries) FindMatchingSubscriptions(ctx context.Context, category, workMode string, tags []string) ([]JobSubscription, error) {
	rows, err := q.db.Query(ctx, `
		SELECT id, user_id, channel, target, categories, work_modes, tags, is_active, created_at
		FROM job_subscriptions
		WHERE is_active = TRUE
		  AND (cardinality(categories) = 0 OR $1::text = ANY(categories))
		  AND (cardinality(work_modes) = 0 OR $2::text = ANY(work_modes))
		  AND (cardinality(tags) = 0 OR tags && $3::text[])
		LIMIT 500`, category, workMode, nonNilSlice(tags))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []JobSubscription{}
	for rows.Next() {
		var s JobSubscription
		if err := rows.Scan(&s.ID, &s.UserID, &s.Channel, &s.Target, &s.Categories, &s.WorkModes, &s.Tags, &s.IsActive, &s.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func nonNilSlice(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}
