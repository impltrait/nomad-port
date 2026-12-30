-- name: CreateOrder :one
INSERT INTO orders (
    order_no, user_id, product_type, target_job_id, amount_cents, currency, pay_channel, status, meta
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, 'pending', $8
)
RETURNING id, order_no, user_id, product_type, target_job_id, amount_cents, currency,
          pay_channel, status, paid_at, meta, created_at, updated_at;

-- name: GetOrderByNo :one
SELECT id, order_no, user_id, product_type, target_job_id, amount_cents, currency,
       pay_channel, status, paid_at, meta, created_at, updated_at
FROM orders
WHERE order_no = $1
LIMIT 1;

-- name: ListOrdersByUser :many
SELECT id, order_no, user_id, product_type, target_job_id, amount_cents, currency,
       pay_channel, status, paid_at, meta, created_at, updated_at
FROM orders
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT 50;

-- name: MarkOrderPaid :one
UPDATE orders
SET status = 'paid', paid_at = NOW()
WHERE order_no = $1 AND status = 'pending'
RETURNING id, order_no, user_id, product_type, target_job_id, amount_cents, currency,
          pay_channel, status, paid_at, meta, created_at, updated_at;
