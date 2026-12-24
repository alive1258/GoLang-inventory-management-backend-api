// Stock HTTP handlers.

package stock

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/yourusername/inventory-management-api/internal/middleware"
	"github.com/yourusername/inventory-management-api/internal/pkg/pagination"
	"github.com/yourusername/inventory-management-api/internal/pkg/response"
)

type Handler struct {
	Service *Service
	Repo    *Repository
}

func NewHandler(s *Service) *Handler {
	return &Handler{Service: s, Repo: NewRepository(s.DB)}
}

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
	pg := pagination.FromContext(c)
	items, total, err := h.Repo.ListBalances(tenantID, pg.Page, pg.Limit)
	if err != nil {
		return response.Internal(c, "failed to fetch stock")
	}
	out := make([]StockBalanceDTO, 0, len(items))
	for _, it := range items {
		out = append(out, StockBalanceDTO{
			ProductID:        it.ProductID,
			WarehouseID:      it.WarehouseID,
			Quantity:         it.Quantity,
			ReservedQuantity: it.ReservedQuantity,
			Available:        it.Quantity.Sub(it.ReservedQuantity),
		})
	}
	return c.JSON(http.StatusOK, response.APIResponse{
		Success: true,
		Data:    out,
		Pagination: &response.Pagination{
			Page:       pg.Page,
			Limit:      pg.Limit,
			Total:      total,
			TotalPages: int((total + int64(pg.Limit) - 1) / int64(pg.Limit)),
		},
	})
}

func (h *Handler) GetProductStock(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	productID, err := uuid.Parse(c.Param("product_id"))
	if err != nil {
		return response.BadRequest(c, "invalid product id")
	}
	var items []StockBalanceDTO
	if err := h.Service.DB.Table("inventory_stocks").
		Select("product_id, warehouse_id, quantity, reserved_quantity").
		Where("tenant_id = ? AND product_id = ?", tenantID, productID).
		Scan(&items).Error; err != nil {
		return response.Internal(c, "failed to fetch stock")
	}
	for i := range items {
		items[i].Available = items[i].Quantity.Sub(items[i].ReservedQuantity)
	}
	return response.OK(c, "ok", items)
}

func (h *Handler) Transactions(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	pg := pagination.FromContext(c)
	items, total, err := h.Repo.ListTransactions(tenantID, pg.Page, pg.Limit)
	if err != nil {
		return response.Internal(c, "failed to fetch transactions")
	}
	return c.JSON(http.StatusOK, response.APIResponse{
		Success: true,
		Data:    items,
		Pagination: &response.Pagination{
			Page:       pg.Page,
			Limit:      pg.Limit,
			Total:      total,
			TotalPages: int((total + int64(pg.Limit) - 1) / int64(pg.Limit)),
		},
	})
}

func (h *Handler) LowStock(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	items, err := h.Repo.LowStock(tenantID)
	if err != nil {
		return response.Internal(c, "failed to fetch low stock")
	}
	return response.OK(c, "ok", items)
}