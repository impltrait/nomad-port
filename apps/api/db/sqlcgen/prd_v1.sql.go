package sqlcgen

import (
	"context"
	"time"
)

// ==================== Blacklist ====================

type BlacklistEntry struct {
	ID         int64     `json:"id"`
	EntryType  string    `json:"entry_type"`
	EntryValue string    `json:"entry_value"`
	Reason     string    `json:"reason"`
	CreatedBy  *int64    `json:"created_by"`
	CreatedAt  time.Time `json:"created_at"`
}

func (q *Queries) IsBlacklisted(ctx context.Context, entryType, entryValue string) (bool, error) {
	var exists bool
	err := q.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM blacklist_entries
			WHERE entry_type = $1 AND LOWER(entry_value) = LOWER($2)
		)`, entryType, entryValue).Scan(&exists)
	return exists, err
}

func (q *Queries) UpsertBlacklistEntry(ctx context.Context, entryType, entryValue, reason string, createdBy int64) error {
	_, err := q.db.Exec(ctx, `
		INSERT INTO blacklist_entries (entry_type, entry_value, reason, created_by)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (entry_type, LOWER(entry_value))
		DO UPDATE SET reason = EXCLUDED.reason`, entryType, entryValue, reason, createdBy)
	return err
}

// ==================== Job Favorites ====================

func (q *Queries) AddFavorite(ctx context.Context, userID, jobID int64) error {
	_, err := q.db.Exec(ctx, `
		INSERT INTO job_favorites (user_id, job_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, job_id) DO NOTHING`, userID, jobID)
	return err
}

func (q *Queries) RemoveFavorite(ctx context.Context, userID, jobID int64) error {
	_, err := q.db.Exec(ctx, `DELETE FROM job_favorites WHERE user_id = $1 AND job_id = $2`, userID, jobID)
	return err
}

func (q *Queries) ListFavoriteJobIDs(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := q.db.Query(ctx, `SELECT job_id FROM job_favorites WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
