package repository

import (
	"context"

	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/platform/postgres"
)

type OrderRepository struct {
	pools  *postgres.Pools
	writer *sqlcgen.Queries
	reader *sqlcgen.Queries
}

func NewOrderRepository(pools *postgres.Pools) *OrderRepository {
	return &OrderRepository{
		pools:  pools,
		writer: sqlcgen.New(pools.Writer),
		reader: sqlcgen.New(pools.Reader),
	}
}

func (r *OrderRepository) Create(ctx context.Context, arg sqlcgen.CreateOrderParams) (sqlcgen.Order, error) {
	return r.writer.CreateOrder(ctx, arg)
}

func (r *OrderRepository) GetByNo(ctx context.Context, orderNo string) (sqlcgen.Order, error) {
	return r.reader.GetOrderByNo(ctx, orderNo)
}

func (r *OrderRepository) ListByUser(ctx context.Context, userID int64) ([]sqlcgen.Order, error) {
	return r.reader.ListOrdersByUser(ctx, userID)
}

// FulfillOrderTx 在单个事务内标记订单已支付并履约（置顶岗位 / 升级会员）
func (r *OrderRepository) FulfillOrderTx(
	ctx context.Context,
	orderNo string,
	fulfill func(txq *sqlcgen.Queries, order sqlcgen.Order) error,
) (sqlcgen.Order, error) {
	tx, err := r.pools.Writer.Begin(ctx)
	if err != nil {
		return sqlcgen.Order{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	txq := sqlcgen.New(tx)
	order, err := txq.MarkOrderPaid(ctx, orderNo)
	if err != nil {
		return sqlcgen.Order{}, err
	}
	if err := fulfill(txq, order); err != nil {
		return sqlcgen.Order{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return sqlcgen.Order{}, err
	}
	return order, nil
}
