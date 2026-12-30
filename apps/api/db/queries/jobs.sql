-- name: CreateJob :one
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
          published_at, expires_at, created_at, updated_at;

-- name: GetJobByID :one
SELECT id, company_id, posted_by_user_id, slug, title, category, work_mode, source_type,
       salary_min, salary_max, salary_currency, salary_period,
       social_security_type, english_level, is_outsourcing,
       tags, location_hint, experience_hint, summary, description_md,
       apply_type, apply_target, extra, status, is_featured, featured_until,
       risk_flag_count, verified_real_count, review_note,
       published_at, expires_at, created_at, updated_at
FROM jobs
WHERE id = $1
LIMIT 1;

-- name: GetPublishedJobBySlug :one
SELECT j.id, j.company_id, j.slug, j.title, j.category, j.work_mode, j.source_type,
       j.salary_min, j.salary_max, j.salary_currency, j.salary_period,
       j.social_security_type, j.english_level, j.is_outsourcing,
       j.tags, j.location_hint, j.experience_hint, j.summary, j.description_md,
       j.apply_type, j.apply_target, j.extra, j.status, j.is_featured, j.featured_until,
       j.risk_flag_count, j.verified_real_count, j.published_at, j.expires_at,
       j.created_at, j.updated_at,
       c.slug AS company_slug, c.name AS company_name, c.legal_name AS company_legal_name,
       c.verify_status AS company_verify_status, c.trust_score AS company_trust_score,
       c.is_overseas_entity AS company_is_overseas,
       c.is_outsourcing_agency AS company_is_outsourcing_agency,
       c.logo_url AS company_logo_url, c.website_url AS company_website_url,
       c.company_size AS company_size, c.industry AS company_industry,
       c.headquarters AS company_headquarters
FROM jobs j
JOIN companies c ON c.id = j.company_id
WHERE j.slug = $1
  AND j.status = 'published'
LIMIT 1;

-- name: ListPublishedJobs :many
SELECT j.id, j.company_id, j.slug, j.title, j.category, j.work_mode, j.source_type,
       j.salary_min, j.salary_max, j.salary_currency, j.salary_period,
       j.social_security_type, j.english_level, j.is_outsourcing,
       j.tags, j.location_hint, j.experience_hint, j.summary,
       j.is_featured, j.featured_until, j.risk_flag_count, j.verified_real_count,
       j.published_at,
       c.slug AS company_slug, c.name AS company_name,
       c.verify_status AS company_verify_status, c.trust_score AS company_trust_score,
       c.is_overseas_entity AS company_is_overseas, c.logo_url AS company_logo_url
FROM jobs j
JOIN companies c ON c.id = j.company_id
WHERE j.status = 'published'
  AND (sqlc.narg('q')::text IS NULL OR j.title ILIKE '%' || sqlc.narg('q')::text || '%' OR c.name ILIKE '%' || sqlc.narg('q')::text || '%')
  AND (sqlc.narg('category')::text IS NULL OR j.category = sqlc.narg('category')::text)
  AND (sqlc.narg('work_mode')::text IS NULL OR j.work_mode = sqlc.narg('work_mode')::text)
  AND (sqlc.narg('source_type')::text IS NULL OR j.source_type = sqlc.narg('source_type')::text)
  AND (sqlc.narg('social_security_type')::text IS NULL OR j.social_security_type = sqlc.narg('social_security_type')::text)
  AND (sqlc.narg('english_level')::text IS NULL OR j.english_level = sqlc.narg('english_level')::text)
  AND (sqlc.narg('is_outsourcing')::boolean IS NULL OR j.is_outsourcing = sqlc.narg('is_outsourcing')::boolean)
  AND (sqlc.narg('featured_only')::boolean IS NULL OR j.is_featured = TRUE)
  AND (sqlc.narg('company_id')::bigint IS NULL OR j.company_id = sqlc.narg('company_id')::bigint)
  AND (sqlc.narg('tags')::text[] IS NULL OR j.tags @> sqlc.narg('tags')::text[])
ORDER BY (j.is_featured AND (j.featured_until IS NULL OR j.featured_until > NOW())) DESC,
         j.published_at DESC NULLS LAST,
         j.id DESC
LIMIT $1 OFFSET $2;

-- name: CountPublishedJobs :one
SELECT COUNT(*)::bigint
FROM jobs j
JOIN companies c ON c.id = j.company_id
WHERE j.status = 'published'
  AND (sqlc.narg('q')::text IS NULL OR j.title ILIKE '%' || sqlc.narg('q')::text || '%' OR c.name ILIKE '%' || sqlc.narg('q')::text || '%')
  AND (sqlc.narg('category')::text IS NULL OR j.category = sqlc.narg('category')::text)
  AND (sqlc.narg('work_mode')::text IS NULL OR j.work_mode = sqlc.narg('work_mode')::text)
  AND (sqlc.narg('source_type')::text IS NULL OR j.source_type = sqlc.narg('source_type')::text)
  AND (sqlc.narg('social_security_type')::text IS NULL OR j.social_security_type = sqlc.narg('social_security_type')::text)
  AND (sqlc.narg('english_level')::text IS NULL OR j.english_level = sqlc.narg('english_level')::text)
  AND (sqlc.narg('is_outsourcing')::boolean IS NULL OR j.is_outsourcing = sqlc.narg('is_outsourcing')::boolean)
  AND (sqlc.narg('featured_only')::boolean IS NULL OR j.is_featured = TRUE)
  AND (sqlc.narg('company_id')::bigint IS NULL OR j.company_id = sqlc.narg('company_id')::bigint)
  AND (sqlc.narg('tags')::text[] IS NULL OR j.tags @> sqlc.narg('tags')::text[]);

-- name: GetCategoryCounts :many
SELECT category, COUNT(*)::bigint AS count
FROM jobs
WHERE status = 'published'
GROUP BY category
ORDER BY count DESC;

-- name: GetWorkModeCounts :many
SELECT work_mode, COUNT(*)::bigint AS count
FROM jobs
WHERE status = 'published'
GROUP BY work_mode
ORDER BY count DESC;

-- name: GetTopTags :many
SELECT tag, COUNT(*)::bigint AS count
FROM (
    SELECT UNNEST(tags) AS tag
    FROM jobs
    WHERE status = 'published'
) t
GROUP BY tag
ORDER BY count DESC, tag ASC
LIMIT $1;

-- name: ListPendingJobs :many
SELECT j.id, j.company_id, j.slug, j.title, j.category, j.work_mode, j.source_type,
       j.salary_min, j.salary_max, j.salary_currency, j.salary_period,
       j.social_security_type, j.english_level, j.is_outsourcing,
       j.status, j.created_at,
       c.name AS company_name, c.verify_status AS company_verify_status
FROM jobs j
JOIN companies c ON c.id = j.company_id
WHERE j.status = 'pending_review'
ORDER BY j.created_at ASC
LIMIT $1 OFFSET $2;

-- name: ReviewJob :one
UPDATE jobs
SET status = $2,
    review_note = $3,
    published_at = CASE WHEN $2 = 'published' AND published_at IS NULL THEN NOW() ELSE published_at END,
    expires_at = CASE WHEN $2 = 'published' AND expires_at IS NULL THEN NOW() + INTERVAL '45 days' ELSE expires_at END
WHERE id = $1
RETURNING id, slug, category, company_id, status, review_note, published_at, expires_at;

-- name: RecalcJobFeedbackCounters :exec
UPDATE jobs j
SET risk_flag_count = COALESCE((
        SELECT COUNT(*)::int FROM job_feedbacks f
        WHERE f.job_id = j.id
          AND f.review_status = 'confirmed'
          AND f.feedback_type <> 'verified_real'
    ), 0),
    verified_real_count = COALESCE((
        SELECT COUNT(*)::int FROM job_feedbacks f
        WHERE f.job_id = j.id
          AND f.review_status = 'confirmed'
          AND f.feedback_type = 'verified_real'
    ), 0)
WHERE j.id = $1;

-- name: ExpireStaleJobs :execrows
UPDATE jobs
SET status = 'expired'
WHERE status = 'published'
  AND expires_at IS NOT NULL
  AND expires_at < NOW();
