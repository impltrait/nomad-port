package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/platform/cache"
	"github.com/nomad-port/api/internal/platform/queue"
	"github.com/nomad-port/api/internal/repository"
)

type ProductSpec struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	AmountCents int32  `json:"amount_cents"`
	DurationDay int    `json:"duration_days"`
	NeedsJobID  bool   `json:"needs_job_id"`
}

var ProductCatalog = map[string]ProductSpec{
	"job_feature_7d": {
		Code:        "job_feature_7d",
		Name:        "岗位首页置顶 7 天",
		AmountCents: 19900,
		DurationDay: 7,
		NeedsJobID:  true,
	},
	"job_feature_30d": {
		Code:        "job_feature_30d",
		Name:        "岗位首页置顶 30 天",
		AmountCents: 59900,
		DurationDay: 30,
		NeedsJobID:  true,
	},
	"pro_monthly": {
		Code:        "pro_monthly",
		Name:        "Pro 会员月卡（全网聚合库 + 秒级推送 + AI 匹配）",
		AmountCents: 4900,
		DurationDay: 30,
	},
	"pro_yearly": {
		Code:        "pro_yearly",
		Name:        "Pro 会员年卡（立省 40%）",
		AmountCents: 34900,
		DurationDay: 365,
	},
}

type OrderService struct {
	orders   *repository.OrderRepository
	jobs     *repository.JobRepository
	cache    *cache.MultiLevel
	enqueuer *queue.Enqueuer
	env      string
}

func NewOrderService(
	orders *repository.OrderRepository,
	jobs *repository.JobRepository,
	cache *cache.MultiLevel,
	enqueuer *queue.Enqueuer,
	env string,
) *OrderService {
	return &OrderService{
		orders:   orders,
		jobs:     jobs,
		cache:    cache,
		enqueuer: enqueuer,
		env:      env,
	}
}

type CreateOrderInput struct {
	ProductType string `json:"product_type"`
	TargetJobID *int64 `json:"target_job_id"`
	PayChannel  string `json:"pay_channel"`
}

func (s *OrderService) Create(ctx context.Context, userID int64, in CreateOrderInput) (sqlcgen.Order, error) {
	spec, ok := ProductCatalog[in.ProductType]
	if !ok {
		return sqlcgen.Order{}, domain.NewAppError(http.StatusBadRequest, "INVALID_PRODUCT", "不支持的商品类型")
	}
	if spec.NeedsJobID {
		if in.TargetJobID == nil || *in.TargetJobID <= 0 {
			return sqlcgen.Order{}, domain.NewAppError(http.StatusBadRequest, "JOB_ID_REQUIRED", "置顶商品需指定岗位 ID")
		}
		if _, err := s.jobs.GetByID(ctx, *in.TargetJobID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return sqlcgen.Order{}, domain.ErrNotFound
			}
			return sqlcgen.Order{}, err
		}
	}

	channel := in.PayChannel
	if channel == "" {
		channel = "wechat_pay"
	}
	if channel != "wechat_pay" && channel != "alipay" && channel != "mock_dev" {
		return sqlcgen.Order{}, domain.NewAppError(http.StatusBadRequest, "INVALID_PAY_CHANNEL", "不支持的支付方式")
	}

	orderNo := generateOrderNo()
	return s.orders.Create(ctx, sqlcgen.CreateOrderParams{
		OrderNo:     orderNo,
		UserID:      userID,
		ProductType: spec.Code,
		TargetJobID: in.TargetJobID,
		AmountCents: spec.AmountCents,
		Currency:    "CNY",
		PayChannel:  channel,
	})
}

func (s *OrderService) ListByUser(ctx context.Context, userID int64) ([]sqlcgen.Order, error) {
	return s.orders.ListByUser(ctx, userID)
}

func (s *OrderService) ConfirmMockPayment(ctx context.Context, userID int64, orderNo string) (sqlcgen.Order, error) {
	if s.env == "production" {
		return sqlcgen.Order{}, domain.NewAppError(http.StatusForbidden, "DISABLED_IN_PROD", "生产环境仅接受支付网关签名回调")
	}
	existing, err := s.orders.GetByNo(ctx, orderNo)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlcgen.Order{}, domain.ErrNotFound
		}
		return sqlcgen.Order{}, err
	}
	if existing.UserID != userID {
		return sqlcgen.Order{}, domain.ErrForbidden
	}
	if existing.Status == "paid" {
		return existing, nil
	}

	spec := ProductCatalog[existing.ProductType]
	var revalidatePaths []string

	order, err := s.orders.FulfillOrderTx(ctx, orderNo, func(txq *sqlcgen.Queries, o sqlcgen.Order) error {
		if spec.NeedsJobID && o.TargetJobID != nil {
			jobRow, err := txq.PromoteJobFeatured(ctx, *o.TargetJobID, spec.DurationDay)
			if err != nil {
				return err
			}
			revalidatePaths = []string{"/", "/jobs/" + jobRow.Slug, "/remote/" + jobRow.Category}
			return nil
		}
		_, err := txq.UpgradeUserMembership(ctx, o.UserID, domain.TierPro, spec.DurationDay)
		return err
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlcgen.Order{}, domain.NewAppError(http.StatusConflict, "ORDER_NOT_PENDING", "订单状态不可支付")
		}
		return sqlcgen.Order{}, err
	}

	if len(revalidatePaths) > 0 {
		s.cache.BumpNamespace(ctx, jobListNamespace)
		if s.enqueuer != nil {
			_ = s.enqueuer.EnqueueRevalidateISR(revalidatePaths)
		}
	}
	return order, nil
}

func generateOrderNo() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return fmt.Sprintf("RCN%s%s", time.Now().Format("20060102150405"), hex.EncodeToString(b))
}
