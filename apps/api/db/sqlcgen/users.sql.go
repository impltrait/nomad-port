package sqlcgen

import "context"

const createUser = `
INSERT INTO users (
    email, phone, display_name, password_hash, role, membership_tier, status
) VALUES (
    $1, $2, $3, $4, $5, $6, 'active'
)
RETURNING id, email, phone, display_name, password_hash, role, membership_tier,
          membership_expires_at, wechat_openid, wechat_unionid, status, preferences,
          created_at, updated_at
`

type CreateUserParams struct {
	Email          *string
	Phone          *string
	DisplayName    string
	PasswordHash   string
	Role           string
	MembershipTier string
}

func (q *Queries) CreateUser(ctx context.Context, arg CreateUserParams) (User, error) {
	row := q.db.QueryRow(ctx, createUser,
		arg.Email, arg.Phone, arg.DisplayName, arg.PasswordHash, arg.Role, arg.MembershipTier,
	)
	var i User
	err := row.Scan(
		&i.ID, &i.Email, &i.Phone, &i.DisplayName, &i.PasswordHash, &i.Role, &i.MembershipTier,
		&i.MembershipExpiresAt, &i.WechatOpenid, &i.WechatUnionid, &i.Status, &i.Preferences,
		&i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}

const getUserByID = `
SELECT id, email, phone, display_name, password_hash, role, membership_tier,
       membership_expires_at, wechat_openid, wechat_unionid, status, preferences,
       created_at, updated_at
FROM users
WHERE id = $1
LIMIT 1
`

func (q *Queries) GetUserByID(ctx context.Context, id int64) (User, error) {
	row := q.db.QueryRow(ctx, getUserByID, id)
	var i User
	err := row.Scan(
		&i.ID, &i.Email, &i.Phone, &i.DisplayName, &i.PasswordHash, &i.Role, &i.MembershipTier,
		&i.MembershipExpiresAt, &i.WechatOpenid, &i.WechatUnionid, &i.Status, &i.Preferences,
		&i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}

const getUserByEmail = `
SELECT id, email, phone, display_name, password_hash, role, membership_tier,
       membership_expires_at, wechat_openid, wechat_unionid, status, preferences,
       created_at, updated_at
FROM users
WHERE LOWER(email) = LOWER($1)
LIMIT 1
`

func (q *Queries) GetUserByEmail(ctx context.Context, email string) (User, error) {
	row := q.db.QueryRow(ctx, getUserByEmail, email)
	var i User
	err := row.Scan(
		&i.ID, &i.Email, &i.Phone, &i.DisplayName, &i.PasswordHash, &i.Role, &i.MembershipTier,
		&i.MembershipExpiresAt, &i.WechatOpenid, &i.WechatUnionid, &i.Status, &i.Preferences,
		&i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}

const updateUserPreferences = `
UPDATE users
SET preferences = $2
WHERE id = $1
RETURNING id, email, phone, display_name, password_hash, role, membership_tier,
          membership_expires_at, wechat_openid, wechat_unionid, status, preferences,
          created_at, updated_at
`

func (q *Queries) UpdateUserPreferences(ctx context.Context, id int64, preferences []byte) (User, error) {
	row := q.db.QueryRow(ctx, updateUserPreferences, id, preferences)
	var i User
	err := row.Scan(
		&i.ID, &i.Email, &i.Phone, &i.DisplayName, &i.PasswordHash, &i.Role, &i.MembershipTier,
		&i.MembershipExpiresAt, &i.WechatOpenid, &i.WechatUnionid, &i.Status, &i.Preferences,
		&i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}
