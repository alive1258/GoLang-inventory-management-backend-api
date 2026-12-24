// Stock module HTTP handlers.

package stock

import (
	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"

	"github.com/yourusername/inventory-management-api/internal/middleware"
	"github.com/yourusername/inventory-management-api/internal/pkg/response"
)

type Handler struct {
	Service *Service
}

func NewHandler(s *Service) *Handler { return &Handler{Service: s} }

func (h *Handler) StockIn(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	var req StockRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}
	input := StockInput{
		TenantID:      tenantID,
		ProductID:     req.ProductID,
		WarehouseID:   req.WarehouseID,
		Quantity:      req.Quantity,
		Notes:         req.Notes,
		CreatedBy:     middleware.UserID(c),
		ReferenceType: "MANUAL",
	}
	if err := h.Service.StockIn(input); err != nil {
		return response.Conflict(c, "STOCK_IN_FAILED", err.Error(), "")
	}
	return response.Created(c, "stock added", nil)
}

func (h *Handler) StockOut(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	var req StockRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}
	input := StockInput{
		TenantID:      tenantID,
		ProductID:     req.ProductID,
		WarehouseID:   req.WarehouseID,
		Quantity:      req.Quantity,
		Notes:         req.Notes,
		CreatedBy:     middleware.UserID(c),
		ReferenceType: "MANUAL",
	}
	if err := h.Service.StockOut(input); err != nil {
		return response.Conflict(c, "INSUFFICIENT_STOCK", err.Error(), "")
	}
	return response.OK(c, "stock deducted", nil)
}

func (h *Handler) ListStock(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	var stocks []StockBalanceDTO
	err = h.Service.DB.Model(&stockModel{}).
		Select("product_id, warehouse_id, quantity, reserved_quantity").
		Where("tenant_id = ?", tenantID).
		Scan(&stocks).Error
	if err != nil {
		return response.Internal(c, "failed to fetch stock")
	}
	for i := range stocks {
		stocks[i].Available = stocks[i].Quantity.Sub(stocks[i].ReservedQuantity)
	}
	return response.OK(c, "ok", stocks)
}

// local alias to avoid importing domain in handler scope directly
type stockModel = domainInventoryStock

// placeholder alias; replaced below by importing domain in a small helper file.
var _ = decimal.Zero