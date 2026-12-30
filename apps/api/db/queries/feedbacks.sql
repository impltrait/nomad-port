-- name: CreateFeedback :one
INSERT INTO job_feedbacks (
    job_id, company_id, reporter_user_id, feedback_type, comment, evidence_urls, review_status
) VALUES (
    $1, $2, $3, $4, $5, $6, 'pending'
)
RETURNING id, job_id, company_id, reporter_user_id, feedback_type, comment,
          evidence_urls, review_status, reviewed_by, reviewed_at, review_note, created_at;

-- name: GetFeedbackByID :one
SELECT id, job_id, company_id, reporter_user_id, feedback_type, comment,
       evidence_urls, review_status, reviewed_by, reviewed_at, review_note, created_at
FROM job_feedbacks
WHERE id = $1
LIMIT 1;

-- name: ListConfirmedFeedbacksByJob :many
SELECT f.id, f.job_id, f.feedback_type, f.comment, f.created_at,
       u.display_name AS reporter_name
FROM job_feedbacks f
JOIN users u ON u.id = f.reporter_user_id
WHERE f.job_id = $1
  AND f.review_status = 'confirmed'
ORDER BY f.created_at DESC
LIMIT $2;

-- name: GetFeedbackSummaryByJob :many
SELECT feedback_type, COUNT(*)::bigint AS count
FROM job_feedbacks
WHERE job_id = $1
  AND review_status = 'confirmed'
GROUP BY feedback_type;

-- name: ListPendingFeedbacks :many
SELECT f.id, f.job_id, f.company_id, f.reporter_user_id, f.feedback_type,
       f.comment, f.evidence_urls, f.review_status, f.created_at,
       j.title AS job_title, j.slug AS job_slug,
       c.name AS company_name,
       u.display_name AS reporter_name
FROM job_feedbacks f
JOIN jobs j ON j.id = f.job_id
JOIN companies c ON c.id = f.company_id
JOIN users u ON u.id = f.reporter_user_id
WHERE f.review_status = 'pending'
ORDER BY f.created_at ASC
LIMIT $1 OFFSET $2;

-- name: ReviewFeedback :one
UPDATE job_feedbacks
SET review_status = $2,
    reviewed_by = $3,
    reviewed_at = NOW(),
    review_note = $4
WHERE id = $1
RETURNING id, job_id, company_id, feedback_type, review_status, reviewed_by, reviewed_at, review_note;

-- name: GetCompanyFeedbackStats :one
SELECT
    COUNT(*) FILTER (WHERE review_status = 'confirmed' AND feedback_type <> 'verified_real')::bigint AS risk_count,
    COUNT(*) FILTER (WHERE review_status = 'confirmed' AND feedback_type = 'verified_real')::bigint AS real_count
FROM job_feedbacks
WHERE company_id = $1;
