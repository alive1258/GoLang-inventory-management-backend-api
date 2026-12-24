// Inventory HTTP handlers.

package inventory

import (
	"github.com/labstack/echo/v4"

	"github.com/yourusername/inventory-management-api/internal/middleware"
	"github.com/yourusername/inventory-management-api/internal/pkg/pagination"
	"github.com/yourusername/inventory-management-api/internal/pkg/response"
)

type Handler struct {
	Service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{Service: s}
}

func (h *Handler) ListBalances(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	pg := pagination.FromContext(c)
	items, total, err := h.Service.ListBalances(tenantID, pg.Page, pg.Limit)
	if err != nil {
		return response.Internal(c, "failed to list stock balances")
	}
	return c.JSON(200, response.APIResponse{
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

func (h *Handler) ListTransactions(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	pg := pagination.FromContext(c)
	items, total, err := h.Service.ListTransactions(tenantID, pg.Page, pg.Limit)
	if err != nil {
		return response.Internal(c, "failed to list transactions")
	}
	return c.JSON(200, response.APIResponse{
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
	items, err := h.Service.LowStock(tenantID)
	if err != nil {
		return response.Internal(c, "failed to fetch low stock")
	}
	return response.OK(c, "ok", items)
}

func (h *Handler) Reserve(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	var req ReservationRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}
	if err := h.Service.Reserve(tenantID, req); err != nil {
		return response.Conflict(c, "RESERVE_FAILED", err.Error(), "")
	}
	return response.OK(c, "stock reserved", nil)
}

func (h *Handler) Release(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	var req ReservationRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}
	if err := h.Service.Release(tenantID, req); err != nil {
		return response.Conflict(c, "RELEASE_FAILED", err.Error(), "")
	}
	return response.OK(c, "reservation released", nil)
}