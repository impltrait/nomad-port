package sqlcgen

import (
	"context"
	"time"
)

type Order struct {
	ID          int64      `json:"id"`
	OrderNo     string     `json:"order_no"`
	UserID      int64      `json:"user_id"`
	ProductType string     `json:"product_type"`
	TargetJobID *int64     `json:"target_job_id"`
	AmountCents int32      `json:"amount_cents"`
	Currency    string     `json:"currency"`
	PayChannel  string     `json:"pay_channel"`
	Status      string     `json:"status"`
	PaidAt      *time.Time `json:"paid_at"`
	Meta        []byte     `json:"meta"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateOrderParams struct {
	OrderNo     string
	UserID      int64
	ProductType string
	TargetJobID *int64
	AmountCents int32
	Currency    string
	PayChannel  string
	Meta        []byte
}

func (q *Queries) CreateOrder(ctx context.Context, arg CreateOrderParams) (Order, error) {
	meta := arg.Meta
	if len(meta) == 0 {
		meta = []byte("{}")
	}
	row := q.db.QueryRow(ctx, `
		INSERT INTO orders (order_no, user_id, product_type, target_job_id, amount_cents, currency, pay_channel, status, meta)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'pending', $8)
		RETURNING id, order_no, user_id, product_type, target_job_id, amount_cents, currency,
		          pay_channel, status, paid_at, meta, created_at, updated_at`,
		arg.OrderNo, arg.UserID, arg.ProductType, arg.TargetJobID, arg.AmountCents, arg.Currency, arg.PayChannel, meta,
	)
	var o Order
	err := row.Scan(
		&o.ID, &o.OrderNo, &o.UserID, &o.ProductType, &o.TargetJobID, &o.AmountCents, &o.Currency,
		&o.PayChannel, &o.Status, &o.PaidAt, &o.Meta, &o.CreatedAt, &o.UpdatedAt,
	)
	return o, err
}

func (q *Queries) GetOrderByNo(ctx context.Context, orderNo string) (Order, error) {
	row := q.db.QueryRow(ctx, `
		SELECT id, order_no, user_id, product_type, target_job_id, amount_cents, currency,
		       pay_channel, status, paid_at, meta, created_at, updated_at
		FROM orders WHERE order_no = $1 LIMIT 1`, orderNo)
	var o Order
	err := row.Scan(
		&o.ID, &o.OrderNo, &o.UserID, &o.ProductType, &o.TargetJobID, &o.AmountCents, &o.Currency,
		&o.PayChannel, &o.Status, &o.PaidAt, &o.Meta, &o.CreatedAt, &o.UpdatedAt,
	)
	return o, err
}

func (q *Queries) ListOrdersByUser(ctx context.Context, userID int64) ([]Order, error) {
	rows, err := q.db.Query(ctx, `
		SELECT id, order_no, user_id, product_type, target_job_id, amount_cents, currency,
		       pay_channel, status, paid_at, meta, created_at, updated_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 50`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Order{}
	for rows.Next() {
		var o Order
		if err := rows.Scan(
			&o.ID, &o.OrderNo, &o.UserID, &o.ProductType, &o.TargetJobID, &o.AmountCents, &o.Currency,
			&o.PayChannel, &o.Status, &o.PaidAt, &o.Meta, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (q *Queries) MarkOrderPaid(ctx context.Context, orderNo string) (Order, error) {
	row := q.db.QueryRow(ctx, `
		UPDATE orders
		SET status = 'paid', paid_at = NOW()
		WHERE order_no = $1 AND status = 'pending'
		RETURNING id, order_no, user_id, product_type, target_job_id, amount_cents, currency,
		          pay_channel, status, paid_at, meta, created_at, updated_at`, orderNo)
	var o Order
	err := row.Scan(
		&o.ID, &o.OrderNo, &o.UserID, &o.ProductType, &o.TargetJobID, &o.AmountCents, &o.Currency,
		&o.PayChannel, &o.Status, &o.PaidAt, &o.Meta, &o.CreatedAt, &o.UpdatedAt,
	)
	return o, err
}

func (q *Queries) UpgradeUserMembership(ctx context.Context, userID int64, tier string, durationDays int) (User, error) {
	row := q.db.QueryRow(ctx, `
		UPDATE users
		SET membership_tier = $2,
		    membership_expires_at = GREATEST(COALESCE(membership_expires_at, NOW()), NOW()) + make_interval(days => $3::int)
		WHERE id = $1
		RETURNING id, email, phone, display_name, password_hash, role, membership_tier,
		          membership_expires_at, wechat_openid, wechat_unionid, status, preferences,
		          created_at, updated_at`, userID, tier, durationDays)
	var i User
	err := row.Scan(
		&i.ID, &i.Email, &i.Phone, &i.DisplayName, &i.PasswordHash, &i.Role, &i.MembershipTier,
		&i.MembershipExpiresAt, &i.WechatOpenid, &i.WechatUnionid, &i.Status, &i.Preferences,
		&i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}

func (q *Queries) PromoteJobFeatured(ctx context.Context, jobID int64, durationDays int) (ReviewJobRow, error) {
	row := q.db.QueryRow(ctx, `
		UPDATE jobs
		SET is_featured = TRUE,
		    featured_until = GREATEST(COALESCE(featured_until, NOW()), NOW()) + make_interval(days => $2::int)
		WHERE id = $1
		RETURNING id, slug, category, company_id, status, review_note, published_at, expires_at`,
		jobID, durationDays,
	)
	var r ReviewJobRow
	err := row.Scan(&r.ID, &r.Slug, &r.Category, &r.CompanyID, &r.Status, &r.ReviewNote, &r.PublishedAt, &r.ExpiresAt)
	return r, err
}
