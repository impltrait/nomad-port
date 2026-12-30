package sqlcgen

import (
	"context"
	"time"
)

type CreateFeedbackParams struct {
	JobID          int64
	CompanyID      int64
	ReporterUserID int64
	FeedbackType   string
	Comment        string
	EvidenceUrls   []string
}

func (q *Queries) CreateFeedback(ctx context.Context, arg CreateFeedbackParams) (JobFeedback, error) {
	urls := arg.EvidenceUrls
	if urls == nil {
		urls = []string{}
	}
	row := q.db.QueryRow(ctx, `
		INSERT INTO job_feedbacks (
		    job_id, company_id, reporter_user_id, feedback_type, comment, evidence_urls, review_status
		) VALUES ($1, $2, $3, $4, $5, $6, 'pending')
		RETURNING id, job_id, company_id, reporter_user_id, feedback_type, comment,
		          evidence_urls, review_status, reviewed_by, reviewed_at, review_note, created_at`,
		arg.JobID, arg.CompanyID, arg.ReporterUserID, arg.FeedbackType, arg.Comment, urls,
	)
	var i JobFeedback
	err := row.Scan(
		&i.ID, &i.JobID, &i.CompanyID, &i.ReporterUserID, &i.FeedbackType, &i.Comment,
		&i.EvidenceUrls, &i.ReviewStatus, &i.ReviewedBy, &i.ReviewedAt, &i.ReviewNote, &i.CreatedAt,
	)
	return i, err
}

func (q *Queries) GetFeedbackByID(ctx context.Context, id int64) (JobFeedback, error) {
	row := q.db.QueryRow(ctx, `
		SELECT id, job_id, company_id, reporter_user_id, feedback_type, comment,
		       evidence_urls, review_status, reviewed_by, reviewed_at, review_note, created_at
		FROM job_feedbacks WHERE id = $1 LIMIT 1`, id)
	var i JobFeedback
	err := row.Scan(
		&i.ID, &i.JobID, &i.CompanyID, &i.ReporterUserID, &i.FeedbackType, &i.Comment,
		&i.EvidenceUrls, &i.ReviewStatus, &i.ReviewedBy, &i.ReviewedAt, &i.ReviewNote, &i.CreatedAt,
	)
	return i, err
}

type ConfirmedFeedbackRow struct {
	ID           int64     `json:"id"`
	JobID        int64     `json:"job_id"`
	FeedbackType string    `json:"feedback_type"`
	Comment      string    `json:"comment"`
	CreatedAt    time.Time `json:"created_at"`
	ReporterName string    `json:"reporter_name"`
}

func (q *Queries) ListConfirmedFeedbacksByJob(ctx context.Context, jobID int64, limit int32) ([]ConfirmedFeedbackRow, error) {
	rows, err := q.db.Query(ctx, `
		SELECT f.id, f.job_id, f.feedback_type, f.comment, f.created_at, u.display_name
		FROM job_feedbacks f
		JOIN users u ON u.id = f.reporter_user_id
		WHERE f.job_id = $1 AND f.review_status = 'confirmed'
		ORDER BY f.created_at DESC
		LIMIT $2`, jobID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ConfirmedFeedbackRow{}
	for rows.Next() {
		var r ConfirmedFeedbackRow
		if err := rows.Scan(&r.ID, &r.JobID, &r.FeedbackType, &r.Comment, &r.CreatedAt, &r.ReporterName); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (q *Queries) GetFeedbackSummaryByJob(ctx context.Context, jobID int64) ([]FacetCount, error) {
	rows, err := q.db.Query(ctx, `
		SELECT feedback_type, COUNT(*)::bigint AS count
		FROM job_feedbacks
		WHERE job_id = $1 AND review_status = 'confirmed'
		GROUP BY feedback_type`, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FacetCount{}
	for rows.Next() {
		var f FacetCount
		if err := rows.Scan(&f.Key, &f.Count); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

type PendingFeedbackRow struct {
	ID             int64     `json:"id"`
	JobID          int64     `json:"job_id"`
	CompanyID      int64     `json:"company_id"`
	ReporterUserID int64     `json:"reporter_user_id"`
	FeedbackType   string    `json:"feedback_type"`
	Comment        string    `json:"comment"`
	EvidenceUrls   []string  `json:"evidence_urls"`
	ReviewStatus   string    `json:"review_status"`
	CreatedAt      time.Time `json:"created_at"`
	JobTitle       string    `json:"job_title"`
	JobSlug        string    `json:"job_slug"`
	CompanyName    string    `json:"company_name"`
	ReporterName   string    `json:"reporter_name"`
}

func (q *Queries) ListPendingFeedbacks(ctx context.Context, limit, offset int32) ([]PendingFeedbackRow, error) {
	rows, err := q.db.Query(ctx, `
		SELECT f.id, f.job_id, f.company_id, f.reporter_user_id, f.feedback_type,
		       f.comment, f.evidence_urls, f.review_status, f.created_at,
		       j.title, j.slug, c.name, u.display_name
		FROM job_feedbacks f
		JOIN jobs j ON j.id = f.job_id
		JOIN companies c ON c.id = f.company_id
		JOIN users u ON u.id = f.reporter_user_id
		WHERE f.review_status = 'pending'
		ORDER BY f.created_at ASC
		LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PendingFeedbackRow{}
	for rows.Next() {
		var r PendingFeedbackRow
		if err := rows.Scan(
			&r.ID, &r.JobID, &r.CompanyID, &r.ReporterUserID, &r.FeedbackType,
			&r.Comment, &r.EvidenceUrls, &r.ReviewStatus, &r.CreatedAt,
			&r.JobTitle, &r.JobSlug, &r.CompanyName, &r.ReporterName,
		); err != nil {
			return nil, err
		}
		if r.EvidenceUrls == nil {
			r.EvidenceUrls = []string{}
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type ReviewFeedbackRow struct {
	ID           int64      `json:"id"`
	JobID        int64      `json:"job_id"`
	CompanyID    int64      `json:"company_id"`
	FeedbackType string     `json:"feedback_type"`
	ReviewStatus string     `json:"review_status"`
	ReviewedBy   *int64     `json:"reviewed_by"`
	ReviewedAt   *time.Time `json:"reviewed_at"`
	ReviewNote   string     `json:"review_note"`
}

func (q *Queries) ReviewFeedback(ctx context.Context, id int64, status string, reviewerID int64, note string) (ReviewFeedbackRow, error) {
	row := q.db.QueryRow(ctx, `
		UPDATE job_feedbacks
		SET review_status = $2, reviewed_by = $3, reviewed_at = NOW(), review_note = $4
		WHERE id = $1
		RETURNING id, job_id, company_id, feedback_type, review_status, reviewed_by, reviewed_at, review_note`,
		id, status, reviewerID, note,
	)
	var r ReviewFeedbackRow
	err := row.Scan(&r.ID, &r.JobID, &r.CompanyID, &r.FeedbackType, &r.ReviewStatus, &r.ReviewedBy, &r.ReviewedAt, &r.ReviewNote)
	return r, err
}

type CompanyFeedbackStats struct {
	RiskCount int64 `json:"risk_count"`
	RealCount int64 `json:"real_count"`
}

func (q *Queries) GetCompanyFeedbackStats(ctx context.Context, companyID int64) (CompanyFeedbackStats, error) {
	var s CompanyFeedbackStats
	err := q.db.QueryRow(ctx, `
		SELECT
		    COUNT(*) FILTER (WHERE review_status = 'confirmed' AND feedback_type <> 'verified_real')::bigint,
		    COUNT(*) FILTER (WHERE review_status = 'confirmed' AND feedback_type = 'verified_real')::bigint
		FROM job_feedbacks
		WHERE company_id = $1`, companyID).Scan(&s.RiskCount, &s.RealCount)
	return s, err
}
