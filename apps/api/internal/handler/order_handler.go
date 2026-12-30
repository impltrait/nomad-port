package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/middleware"
	"github.com/nomad-port/api/internal/service"
)

type OrderHandler struct {
	orders *service.OrderService
}

func NewOrderHandler(orders *service.OrderService) *OrderHandler {
	return &OrderHandler{orders: orders}
}

func (h *OrderHandler) Catalog(c *gin.Context) {
	items := []service.ProductSpec{
		service.ProductCatalog["pro_monthly"],
		service.ProductCatalog["pro_yearly"],
		service.ProductCatalog["job_feature_7d"],
		service.ProductCatalog["job_feature_30d"],
	}
	ok(c, items)
}

func (h *OrderHandler) Create(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	var in service.CreateOrderInput
	if err := c.ShouldBindJSON(&in); err != nil {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_JSON", "请求体格式错误"))
		return
	}
	order, err := h.orders.Create(c.Request.Context(), uid, in)
	if err != nil {
		handleErr(c, err)
		return
	}
	created(c, order)
}

func (h *OrderHandler) List(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	items, err := h.orders.ListByUser(c.Request.Context(), uid)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, items)
}

func (h *OrderHandler) MockPay(c *gin.Context) {
	uid, exists := middleware.GetUserID(c)
	if !exists {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	order, err := h.orders.ConfirmMockPayment(c.Request.Context(), uid, c.Param("orderNo"))
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, order)
}
