package sqlcgen

import (
	"context"
	"time"
)

type SystemSetting struct {
	Key       string    `json:"key"`
	Value     []byte    `json:"value"`
	UpdatedBy *int64    `json:"updated_by"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (q *Queries) GetSystemSetting(ctx context.Context, key string) (SystemSetting, error) {
	row := q.db.QueryRow(ctx, `
		SELECT key, value, updated_by, updated_at
		FROM system_settings WHERE key = $1 LIMIT 1`, key)
	var s SystemSetting
	err := row.Scan(&s.Key, &s.Value, &s.UpdatedBy, &s.UpdatedAt)
	return s, err
}

func (q *Queries) ListSystemSettings(ctx context.Context) ([]SystemSetting, error) {
	rows, err := q.db.Query(ctx, `
		SELECT key, value, updated_by, updated_at
		FROM system_settings ORDER BY key ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SystemSetting{}
	for rows.Next() {
		var s SystemSetting
		if err := rows.Scan(&s.Key, &s.Value, &s.UpdatedBy, &s.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (q *Queries) UpsertSystemSetting(ctx context.Context, key string, value []byte, updatedBy int64) (SystemSetting, error) {
	row := q.db.QueryRow(ctx, `
		INSERT INTO system_settings (key, value, updated_by)
		VALUES ($1, $2, $3)
		ON CONFLICT (key)
		DO UPDATE SET value = EXCLUDED.value, updated_by = EXCLUDED.updated_by, updated_at = NOW()
		RETURNING key, value, updated_by, updated_at`, key, value, updatedBy)
	var s SystemSetting
	err := row.Scan(&s.Key, &s.Value, &s.UpdatedBy, &s.UpdatedAt)
	return s, err
}

func (q *Queries) UpdateUserProfile(ctx context.Context, userID int64, displayName string, phone *string, preferences []byte) (User, error) {
	if len(preferences) == 0 {
		preferences = []byte("{}")
	}
	row := q.db.QueryRow(ctx, `
		UPDATE users
		SET display_name = $2,
		    phone = $3,
		    preferences = $4
		WHERE id = $1
		RETURNING id, email, phone, display_name, password_hash, role, membership_tier,
		          membership_expires_at, wechat_openid, wechat_unionid, status, preferences,
		          created_at, updated_at`, userID, displayName, phone, preferences)
	var i User
	err := row.Scan(
		&i.ID, &i.Email, &i.Phone, &i.DisplayName, &i.PasswordHash, &i.Role, &i.MembershipTier,
		&i.MembershipExpiresAt, &i.WechatOpenid, &i.WechatUnionid, &i.Status, &i.Preferences,
		&i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}

func (q *Queries) UpdateUserPassword(ctx context.Context, userID int64, passwordHash string) error {
	_, err := q.db.Exec(ctx, `UPDATE users SET password_hash = $2 WHERE id = $1`, userID, passwordHash)
	return err
}

func (q *Queries) AdminListUsers(ctx context.Context, query *string, limit, offset int32) ([]User, error) {
	rows, err := q.db.Query(ctx, `
		SELECT id, email, phone, display_name, password_hash, role, membership_tier,
		       membership_expires_at, wechat_openid, wechat_unionid, status, preferences,
		       created_at, updated_at
		FROM users
		WHERE ($1::text IS NULL OR email ILIKE '%' || $1::text || '%' OR display_name ILIKE '%' || $1::text || '%')
		ORDER BY id ASC
		LIMIT $2 OFFSET $3`, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []User{}
	for rows.Next() {
		var i User
		if err := rows.Scan(
			&i.ID, &i.Email, &i.Phone, &i.DisplayName, &i.PasswordHash, &i.Role, &i.MembershipTier,
			&i.MembershipExpiresAt, &i.WechatOpenid, &i.WechatUnionid, &i.Status, &i.Preferences,
			&i.CreatedAt, &i.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func (q *Queries) AdminUpdateUserRoleStatus(ctx context.Context, userID int64, role, status string) (User, error) {
	row := q.db.QueryRow(ctx, `
		UPDATE users
		SET role = $2, status = $3
		WHERE id = $1
		RETURNING id, email, phone, display_name, password_hash, role, membership_tier,
		          membership_expires_at, wechat_openid, wechat_unionid, status, preferences,
		          created_at, updated_at`, userID, role, status)
	var i User
	err := row.Scan(
		&i.ID, &i.Email, &i.Phone, &i.DisplayName, &i.PasswordHash, &i.Role, &i.MembershipTier,
		&i.MembershipExpiresAt, &i.WechatOpenid, &i.WechatUnionid, &i.Status, &i.Preferences,
		&i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}
