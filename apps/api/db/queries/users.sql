-- name: CreateUser :one
INSERT INTO users (
    email, phone, display_name, password_hash, role, membership_tier, status
) VALUES (
    $1, $2, $3, $4, $5, $6, 'active'
)
RETURNING id, email, phone, display_name, password_hash, role, membership_tier,
          membership_expires_at, wechat_openid, wechat_unionid, status, preferences,
          created_at, updated_at;

-- name: GetUserByID :one
SELECT id, email, phone, display_name, password_hash, role, membership_tier,
       membership_expires_at, wechat_openid, wechat_unionid, status, preferences,
       created_at, updated_at
FROM users
WHERE id = $1
LIMIT 1;

-- name: GetUserByEmail :one
SELECT id, email, phone, display_name, password_hash, role, membership_tier,
       membership_expires_at, wechat_openid, wechat_unionid, status, preferences,
       created_at, updated_at
FROM users
WHERE LOWER(email) = LOWER($1)
LIMIT 1;

-- name: UpdateUserPreferences :one
UPDATE users
SET preferences = $2
WHERE id = $1
RETURNING id, email, phone, display_name, role, membership_tier,
          membership_expires_at, wechat_openid, wechat_unionid, status, preferences,
          created_at, updated_at;

-- name: BindUserWechat :one
UPDATE users
SET wechat_openid = $2, wechat_unionid = $3
WHERE id = $1
RETURNING id, email, phone, display_name, role, membership_tier,
          membership_expires_at, wechat_openid, wechat_unionid, status, preferences,
          created_at, updated_at;
