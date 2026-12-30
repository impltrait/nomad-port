-- name: UpsertSubscription :one
INSERT INTO job_subscriptions (user_id, channel, target, categories, work_modes, tags, is_active)
VALUES ($1, $2, $3, $4, $5, $6, TRUE)
ON CONFLICT (channel, LOWER(target))
DO UPDATE SET
    user_id = EXCLUDED.user_id,
    categories = EXCLUDED.categories,
    work_modes = EXCLUDED.work_modes,
    tags = EXCLUDED.tags,
    is_active = TRUE
RETURNING id, user_id, channel, target, categories, work_modes, tags, is_active, created_at;

-- name: ListSubscriptionsByUser :many
SELECT id, user_id, channel, target, categories, work_modes, tags, is_active, created_at
FROM job_subscriptions
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: ToggleSubscription :one
UPDATE job_subscriptions
SET is_active = $3
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, channel, target, categories, work_modes, tags, is_active, created_at;

-- name: DeleteSubscription :exec
DELETE FROM job_subscriptions
WHERE id = $1 AND user_id = $2;

-- name: FindMatchingSubscriptions :many
SELECT id, user_id, channel, target, categories, work_modes, tags, is_active, created_at
FROM job_subscriptions
WHERE is_active = TRUE
  AND (cardinality(categories) = 0 OR $1::text = ANY(categories))
  AND (cardinality(work_modes) = 0 OR $2::text = ANY(work_modes))
  AND (cardinality(tags) = 0 OR tags && $3::text[])
LIMIT 500;
