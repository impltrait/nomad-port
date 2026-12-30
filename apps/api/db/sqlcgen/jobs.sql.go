package sqlcgen

import (
	"context"
	"time"
)

const createJob = `
INSERT INTO jobs (
    company_id, posted_by_user_id, slug, title, category, work_mode, source_type,
    salary_min, salary_max, salary_currency, salary_period,
    social_security_type, english_level, is_outsourcing,
    tags, location_hint, experience_hint, summary, description_md,
    apply_type, apply_target, extra, status, is_featured, featured_until,
    published_at, expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11,
    $12, $13, $14,
    $15, $16, $17, $18, $19,
    $20, $21, $22, $23, $24, $25,
    $26, $27
)
RETURNING id, company_id, posted_by_user_id, slug, title, category, work_mode, source_type,
          salary_min, salary_max, salary_currency, salary_period,
          social_security_type, english_level, is_outsourcing,
          tags, location_hint, experience_hint, summary, description_md,
          apply_type, apply_target, extra, status, is_featured, featured_until,
          risk_flag_count, verified_real_count, review_note,
          published_at, expires_at, created_at, updated_at
`

type CreateJobParams struct {
	CompanyID          int64
	PostedByUserID     *int64
	Slug               string
	Title              string
	Category           string
	WorkMode           string
	SourceType         string
	SalaryMin          int32
	SalaryMax          int32
	SalaryCurrency     string
	SalaryPeriod       string
	SocialSecurityType string
	EnglishLevel       string
	IsOutsourcing      bool
	Tags               []string
	LocationHint       string
	ExperienceHint     string
	Summary            string
	DescriptionMd      string
	ApplyType          string
	ApplyTarget        string
	Extra              []byte
	Status             string
	IsFeatured         bool
	FeaturedUntil      *time.Time
	PublishedAt        *time.Time
	ExpiresAt          *time.Time
}

func (q *Queries) CreateJob(ctx context.Context, arg CreateJobParams) (Job, error) {
	tags := arg.Tags
	if tags == nil {
		tags = []string{}
	}
	extra := arg.Extra
	if len(extra) == 0 {
		extra = []byte("{}")
	}
	row := q.db.QueryRow(ctx, createJob,
		arg.CompanyID, arg.PostedByUserID, arg.Slug, arg.Title, arg.Category, arg.WorkMode, arg.SourceType,
		arg.SalaryMin, arg.SalaryMax, arg.SalaryCurrency, arg.SalaryPeriod,
		arg.SocialSecurityType, arg.EnglishLevel, arg.IsOutsourcing,
		tags, arg.LocationHint, arg.ExperienceHint, arg.Summary, arg.DescriptionMd,
		arg.ApplyType, arg.ApplyTarget, extra, arg.Status, arg.IsFeatured, arg.FeaturedUntil,
		arg.PublishedAt, arg.ExpiresAt,
	)
	var i Job
	err := row.Scan(
		&i.ID, &i.CompanyID, &i.PostedByUserID, &i.Slug, &i.Title, &i.Category, &i.WorkMode, &i.SourceType,
		&i.SalaryMin, &i.SalaryMax, &i.SalaryCurrency, &i.SalaryPeriod,
		&i.SocialSecurityType, &i.EnglishLevel, &i.IsOutsourcing,
		&i.Tags, &i.LocationHint, &i.ExperienceHint, &i.Summary, &i.DescriptionMd,
		&i.ApplyType, &i.ApplyTarget, &i.Extra, &i.Status, &i.IsFeatured, &i.FeaturedUntil,
		&i.RiskFlagCount, &i.VerifiedRealCount, &i.ReviewNote,
		&i.PublishedAt, &i.ExpiresAt, &i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}

const getJobByID = `
SELECT id, company_id, posted_by_user_id, slug, title, category, work_mode, source_type,
       salary_min, salary_max, salary_currency, salary_period,
       social_security_type, english_level, is_outsourcing,
       tags, location_hint, experience_hint, summary, description_md,
       apply_type, apply_target, extra, status, is_featured, featured_until,
       risk_flag_count, verified_real_count, review_note,
       published_at, expires_at, created_at, updated_at
FROM jobs
WHERE id = $1
LIMIT 1
`

func (q *Queries) GetJobByID(ctx context.Context, id int64) (Job, error) {
	row := q.db.QueryRow(ctx, getJobByID, id)
	var i Job
	err := row.Scan(
		&i.ID, &i.CompanyID, &i.PostedByUserID, &i.Slug, &i.Title, &i.Category, &i.WorkMode, &i.SourceType,
		&i.SalaryMin, &i.SalaryMax, &i.SalaryCurrency, &i.SalaryPeriod,
		&i.SocialSecurityType, &i.EnglishLevel, &i.IsOutsourcing,
		&i.Tags, &i.LocationHint, &i.ExperienceHint, &i.Summary, &i.DescriptionMd,
		&i.ApplyType, &i.ApplyTarget, &i.Extra, &i.Status, &i.IsFeatured, &i.FeaturedUntil,
		&i.RiskFlagCount, &i.VerifiedRealCount, &i.ReviewNote,
		&i.PublishedAt, &i.ExpiresAt, &i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}

type JobDetailRow struct {
	ID                         int64      `json:"id"`
	CompanyID                  int64      `json:"company_id"`
	Slug                       string     `json:"slug"`
	Title                      string     `json:"title"`
	Category                   string     `json:"category"`
	WorkMode                   string     `json:"work_mode"`
	SourceType                 string     `json:"source_type"`
	SalaryMin                  int32      `json:"salary_min"`
	SalaryMax                  int32      `json:"salary_max"`
	SalaryCurrency             string     `json:"salary_currency"`
	SalaryPeriod               string     `json:"salary_period"`
	SocialSecurityType         string     `json:"social_security_type"`
	EnglishLevel               string     `json:"english_level"`
	IsOutsourcing              bool       `json:"is_outsourcing"`
	Tags                       []string   `json:"tags"`
	LocationHint               string     `json:"location_hint"`
	ExperienceHint             string     `json:"experience_hint"`
	Summary                    string     `json:"summary"`
	DescriptionMd              string     `json:"description_md"`
	ApplyType                  string     `json:"apply_type"`
	ApplyTarget                string     `json:"apply_target"`
	Extra                      []byte     `json:"extra"`
	Status                     string     `json:"status"`
	IsFeatured                 bool       `json:"is_featured"`
	FeaturedUntil              *time.Time `json:"featured_until"`
	RiskFlagCount              int32      `json:"risk_flag_count"`
	VerifiedRealCount          int32      `json:"verified_real_count"`
	PublishedAt                *time.Time `json:"published_at"`
	ExpiresAt                  *time.Time `json:"expires_at"`
	CreatedAt                  time.Time  `json:"created_at"`
	UpdatedAt                  time.Time  `json:"updated_at"`
	CompanySlug                string     `json:"company_slug"`
	CompanyName                string     `json:"company_name"`
	CompanyLegalName           string     `json:"company_legal_name"`
	CompanyVerifyStatus        string     `json:"company_verify_status"`
	CompanyTrustScore          int16      `json:"company_trust_score"`
	CompanyIsOverseas          bool       `json:"company_is_overseas"`
	CompanyIsOutsourcingAgency bool       `json:"company_is_outsourcing_agency"`
	CompanyLogoUrl             string     `json:"company_logo_url"`
	CompanyWebsiteUrl          string     `json:"company_website_url"`
	CompanySize                string     `json:"company_size"`
	CompanyIndustry            string     `json:"company_industry"`
	CompanyHeadquarters        string     `json:"company_headquarters"`
}

const getPublishedJobBySlug = `
SELECT j.id, j.company_id, j.slug, j.title, j.category, j.work_mode, j.source_type,
       j.salary_min, j.salary_max, j.salary_currency, j.salary_period,
       j.social_security_type, j.english_level, j.is_outsourcing,
       j.tags, j.location_hint, j.experience_hint, j.summary, j.description_md,
       j.apply_type, j.apply_target, j.extra, j.status, j.is_featured, j.featured_until,
       j.risk_flag_count, j.verified_real_count, j.published_at, j.expires_at,
       j.created_at, j.updated_at,
       c.slug, c.name, c.legal_name, c.verify_status, c.trust_score,
       c.is_overseas_entity, c.is_outsourcing_agency,
       c.logo_url, c.website_url, c.company_size, c.industry, c.headquarters
FROM jobs j
JOIN companies c ON c.id = j.company_id
WHERE j.slug = $1
  AND j.status = 'published'
  AND c.verify_status = 'approved'
LIMIT 1
`

func (q *Queries) GetPublishedJobBySlug(ctx context.Context, slug string) (JobDetailRow, error) {
	row := q.db.QueryRow(ctx, getPublishedJobBySlug, slug)
	var i JobDetailRow
	err := row.Scan(
		&i.ID, &i.CompanyID, &i.Slug, &i.Title, &i.Category, &i.WorkMode, &i.SourceType,
		&i.SalaryMin, &i.SalaryMax, &i.SalaryCurrency, &i.SalaryPeriod,
		&i.SocialSecurityType, &i.EnglishLevel, &i.IsOutsourcing,
		&i.Tags, &i.LocationHint, &i.ExperienceHint, &i.Summary, &i.DescriptionMd,
		&i.ApplyType, &i.ApplyTarget, &i.Extra, &i.Status, &i.IsFeatured, &i.FeaturedUntil,
		&i.RiskFlagCount, &i.VerifiedRealCount, &i.PublishedAt, &i.ExpiresAt,
		&i.CreatedAt, &i.UpdatedAt,
		&i.CompanySlug, &i.CompanyName, &i.CompanyLegalName, &i.CompanyVerifyStatus, &i.CompanyTrustScore,
		&i.CompanyIsOverseas, &i.CompanyIsOutsourcingAgency,
		&i.CompanyLogoUrl, &i.CompanyWebsiteUrl, &i.CompanySize, &i.CompanyIndustry, &i.CompanyHeadquarters,
	)
	if i.Tags == nil {
		i.Tags = []string{}
	}
	return i, err
}

type ListPublishedJobsParams struct {
	Limit              int32
	Offset             int32
	Q                  *string
	Category           *string
	WorkMode           *string
	SourceType         *string
	SocialSecurityType *string
	EnglishLevel       *string
	IsOutsourcing      *bool
	FeaturedOnly       *bool
	CompanyID          *int64
	Tags               []string
}

type JobListItemRow struct {
	ID                  int64      `json:"id"`
	CompanyID           int64      `json:"company_id"`
	Slug                string     `json:"slug"`
	Title               string     `json:"title"`
	Category            string     `json:"category"`
	WorkMode            string     `json:"work_mode"`
	SourceType          string     `json:"source_type"`
	SalaryMin           int32      `json:"salary_min"`
	SalaryMax           int32      `json:"salary_max"`
	SalaryCurrency      string     `json:"salary_currency"`
	SalaryPeriod        string     `json:"salary_period"`
	SocialSecurityType  string     `json:"social_security_type"`
	EnglishLevel        string     `json:"english_level"`
	IsOutsourcing       bool       `json:"is_outsourcing"`
	Tags                []string   `json:"tags"`
	LocationHint        string     `json:"location_hint"`
	ExperienceHint      string     `json:"experience_hint"`
	Summary             string     `json:"summary"`
	IsFeatured          bool       `json:"is_featured"`
	FeaturedUntil       *time.Time `json:"featured_until"`
	RiskFlagCount       int32      `json:"risk_flag_count"`
	VerifiedRealCount   int32      `json:"verified_real_count"`
	PublishedAt         *time.Time `json:"published_at"`
	CompanySlug         string     `json:"company_slug"`
	CompanyName         string     `json:"company_name"`
	CompanyVerifyStatus string     `json:"company_verify_status"`
	CompanyTrustScore   int16      `json:"company_trust_score"`
	CompanyIsOverseas   bool       `json:"company_is_overseas"`
	CompanyLogoUrl      string     `json:"company_logo_url"`
}

const listPublishedJobs = `
SELECT j.id, j.company_id, j.slug, j.title, j.category, j.work_mode, j.source_type,
       j.salary_min, j.salary_max, j.salary_currency, j.salary_period,
       j.social_security_type, j.english_level, j.is_outsourcing,
       j.tags, j.location_hint, j.experience_hint, j.summary,
       j.is_featured, j.featured_until, j.risk_flag_count, j.verified_real_count,
       j.published_at,
       c.slug, c.name, c.verify_status, c.trust_score, c.is_overseas_entity, c.logo_url
FROM jobs j
JOIN companies c ON c.id = j.company_id
WHERE j.status = 'published'
  AND c.verify_status = 'approved'
  AND ($3::text IS NULL OR j.title ILIKE '%' || $3::text || '%' OR c.name ILIKE '%' || $3::text || '%')
  AND ($4::text IS NULL OR j.category = $4::text)
  AND ($5::text IS NULL OR j.work_mode = $5::text)
  AND ($6::text IS NULL OR j.source_type = $6::text)
  AND ($7::text IS NULL OR j.social_security_type = $7::text)
  AND ($8::text IS NULL OR j.english_level = $8::text)
  AND ($9::boolean IS NULL OR j.is_outsourcing = $9::boolean)
  AND ($10::boolean IS NULL OR j.is_featured = TRUE)
  AND ($11::bigint IS NULL OR j.company_id = $11::bigint)
  AND ($12::text[] IS NULL OR j.tags @> $12::text[])
ORDER BY (j.is_featured AND (j.featured_until IS NULL OR j.featured_until > NOW())) DESC,
         j.published_at DESC NULLS LAST,
         j.id DESC
LIMIT $1 OFFSET $2
`

func (q *Queries) ListPublishedJobs(ctx context.Context, arg ListPublishedJobsParams) ([]JobListItemRow, error) {
	var tagsArg any = nil
	if len(arg.Tags) > 0 {
		tagsArg = arg.Tags
	}
	rows, err := q.db.Query(ctx, listPublishedJobs,
		arg.Limit, arg.Offset, arg.Q, arg.Category, arg.WorkMode,
		arg.SourceType, arg.SocialSecurityType, arg.EnglishLevel,
		arg.IsOutsourcing, arg.FeaturedOnly, arg.CompanyID, tagsArg,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []JobListItemRow{}
	for rows.Next() {
		var i JobListItemRow
		if err := rows.Scan(
			&i.ID, &i.CompanyID, &i.Slug, &i.Title, &i.Category, &i.WorkMode, &i.SourceType,
			&i.SalaryMin, &i.SalaryMax, &i.SalaryCurrency, &i.SalaryPeriod,
			&i.SocialSecurityType, &i.EnglishLevel, &i.IsOutsourcing,
			&i.Tags, &i.LocationHint, &i.ExperienceHint, &i.Summary,
			&i.IsFeatured, &i.FeaturedUntil, &i.RiskFlagCount, &i.VerifiedRealCount,
			&i.PublishedAt,
			&i.CompanySlug, &i.CompanyName, &i.CompanyVerifyStatus, &i.CompanyTrustScore,
			&i.CompanyIsOverseas, &i.CompanyLogoUrl,
		); err != nil {
			return nil, err
		}
		if i.Tags == nil {
			i.Tags = []string{}
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const countPublishedJobs = `
SELECT COUNT(*)::bigint
FROM jobs j
JOIN companies c ON c.id = j.company_id
WHERE j.status = 'published'
  AND c.verify_status = 'approved'
  AND ($1::text IS NULL OR j.title ILIKE '%' || $1::text || '%' OR c.name ILIKE '%' || $1::text || '%')
  AND ($2::text IS NULL OR j.category = $2::text)
  AND ($3::text IS NULL OR j.work_mode = $3::text)
  AND ($4::text IS NULL OR j.source_type = $4::text)
  AND ($5::text IS NULL OR j.social_security_type = $5::text)
  AND ($6::text IS NULL OR j.english_level = $6::text)
  AND ($7::boolean IS NULL OR j.is_outsourcing = $7::boolean)
  AND ($8::boolean IS NULL OR j.is_featured = TRUE)
  AND ($9::bigint IS NULL OR j.company_id = $9::bigint)
  AND ($10::text[] IS NULL OR j.tags @> $10::text[])
`

func (q *Queries) CountPublishedJobs(ctx context.Context, arg ListPublishedJobsParams) (int64, error) {
	var tagsArg any = nil
	if len(arg.Tags) > 0 {
		tagsArg = arg.Tags
	}
	var count int64
	err := q.db.QueryRow(ctx, countPublishedJobs,
		arg.Q, arg.Category, arg.WorkMode,
		arg.SourceType, arg.SocialSecurityType, arg.EnglishLevel,
		arg.IsOutsourcing, arg.FeaturedOnly, arg.CompanyID, tagsArg,
	).Scan(&count)
	return count, err
}

type FacetCount struct {
	Key   string `json:"key"`
	Count int64  `json:"count"`
}

func (q *Queries) GetCategoryCounts(ctx context.Context) ([]FacetCount, error) {
	rows, err := q.db.Query(ctx, `
		SELECT category, COUNT(*)::bigint AS count
		FROM jobs WHERE status = 'published'
		GROUP BY category ORDER BY count DESC`)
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

func (q *Queries) GetWorkModeCounts(ctx context.Context) ([]FacetCount, error) {
	rows, err := q.db.Query(ctx, `
		SELECT work_mode, COUNT(*)::bigint AS count
		FROM jobs WHERE status = 'published'
		GROUP BY work_mode ORDER BY count DESC`)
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

func (q *Queries) GetTopTags(ctx context.Context, limit int32) ([]FacetCount, error) {
	rows, err := q.db.Query(ctx, `
		SELECT tag, COUNT(*)::bigint AS count
		FROM (SELECT UNNEST(tags) AS tag FROM jobs WHERE status = 'published') t
		GROUP BY tag ORDER BY count DESC, tag ASC LIMIT $1`, limit)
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

type PendingJobRow struct {
	ID                  int64     `json:"id"`
	CompanyID           int64     `json:"company_id"`
	Slug                string    `json:"slug"`
	Title               string    `json:"title"`
	Category            string    `json:"category"`
	WorkMode            string    `json:"work_mode"`
	SourceType          string    `json:"source_type"`
	SalaryMin           int32     `json:"salary_min"`
	SalaryMax           int32     `json:"salary_max"`
	SalaryCurrency      string    `json:"salary_currency"`
	SalaryPeriod        string    `json:"salary_period"`
	SocialSecurityType  string    `json:"social_security_type"`
	EnglishLevel        string    `json:"english_level"`
	IsOutsourcing       bool      `json:"is_outsourcing"`
	Status              string    `json:"status"`
	CreatedAt           time.Time `json:"created_at"`
	CompanyName         string    `json:"company_name"`
	CompanyVerifyStatus string    `json:"company_verify_status"`
}

func (q *Queries) ListPendingJobs(ctx context.Context, limit, offset int32) ([]PendingJobRow, error) {
	rows, err := q.db.Query(ctx, `
		SELECT j.id, j.company_id, j.slug, j.title, j.category, j.work_mode, j.source_type,
		       j.salary_min, j.salary_max, j.salary_currency, j.salary_period,
		       j.social_security_type, j.english_level, j.is_outsourcing,
		       j.status, j.created_at,
		       c.name, c.verify_status
		FROM jobs j
		JOIN companies c ON c.id = j.company_id
		WHERE j.status = 'pending_review'
		ORDER BY j.created_at ASC
		LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PendingJobRow{}
	for rows.Next() {
		var r PendingJobRow
		if err := rows.Scan(
			&r.ID, &r.CompanyID, &r.Slug, &r.Title, &r.Category, &r.WorkMode, &r.SourceType,
			&r.SalaryMin, &r.SalaryMax, &r.SalaryCurrency, &r.SalaryPeriod,
			&r.SocialSecurityType, &r.EnglishLevel, &r.IsOutsourcing,
			&r.Status, &r.CreatedAt, &r.CompanyName, &r.CompanyVerifyStatus,
		); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type ReviewJobRow struct {
	ID          int64      `json:"id"`
	Slug        string     `json:"slug"`
	Category    string     `json:"category"`
	CompanyID   int64      `json:"company_id"`
	Status      string     `json:"status"`
	ReviewNote  string     `json:"review_note"`
	PublishedAt *time.Time `json:"published_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

func (q *Queries) ReviewJob(ctx context.Context, id int64, status, note string) (ReviewJobRow, error) {
	row := q.db.QueryRow(ctx, `
		UPDATE jobs
		SET status = $2,
		    review_note = $3,
		    published_at = CASE WHEN $2 = 'published' AND published_at IS NULL THEN NOW() ELSE published_at END,
		    expires_at = CASE WHEN $2 = 'published' AND expires_at IS NULL THEN NOW() + INTERVAL '45 days' ELSE expires_at END
		WHERE id = $1
		RETURNING id, slug, category, company_id, status, review_note, published_at, expires_at`,
		id, status, note,
	)
	var r ReviewJobRow
	err := row.Scan(&r.ID, &r.Slug, &r.Category, &r.CompanyID, &r.Status, &r.ReviewNote, &r.PublishedAt, &r.ExpiresAt)
	return r, err
}

func (q *Queries) RecalcJobFeedbackCounters(ctx context.Context, jobID int64) error {
	_, err := q.db.Exec(ctx, `
		UPDATE jobs j
		SET risk_flag_count = COALESCE((
		        SELECT COUNT(*)::int FROM job_feedbacks f
		        WHERE f.job_id = j.id AND f.review_status = 'confirmed' AND f.feedback_type <> 'verified_real'
		    ), 0),
		    verified_real_count = COALESCE((
		        SELECT COUNT(*)::int FROM job_feedbacks f
		        WHERE f.job_id = j.id AND f.review_status = 'confirmed' AND f.feedback_type = 'verified_real'
		    ), 0)
		WHERE j.id = $1`, jobID)
	return err
}

func (q *Queries) ExpireStaleJobs(ctx context.Context) (int64, error) {
	tag, err := q.db.Exec(ctx, `
		UPDATE jobs
		SET status = 'closed', close_reason = 'expired', closed_at = NOW()
		WHERE status = 'published' AND expires_at IS NOT NULL AND expires_at < NOW()`)
	return tag.RowsAffected(), err
}
