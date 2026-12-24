// Reports HTTP handlers.

package reports

import (
	"github.com/labstack/echo/v4"

	"github.com/yourusername/inventory-management-api/internal/middleware"
	"github.com/yourusername/inventory-management-api/internal/pkg/response"
)

type Handler struct {
	Service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{Service: s}
}

func (h *Handler) Dashboard(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	summary, err := h.Service.DashboardSummary(tenantID)
	if err != nil {
		return response.Internal(c, "failed to build dashboard")
	}
	return response.OK(c, "ok", summary)
}

func (h *Handler) LowStock(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	rows, err := h.Service.LowStock(tenantID)
	if err != nil {
		return response.Internal(c, "failed to fetch low stock")
	}
	return response.OK(c, "ok", rows)
}

func (h *Handler) Valuation(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	rows, err := h.Service.StockValuation(tenantID)
	if err != nil {
		return response.Internal(c, "failed to compute valuation")
	}
	return response.OK(c, "ok", rows)
}

func (h *Handler) Movement(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	rows, err := h.Service.StockMovement(tenantID, 30)
	if err != nil {
		return response.Internal(c, "failed to compute movement")
	}
	return response.OK(c, "ok", rows)
}

func (h *Handler) Transactions(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	rows, err := h.Service.TransactionHistory(tenantID, 100)
	if err != nil {
		return response.Internal(c, "failed to fetch transactions")
	}
	return response.OK(c, "ok", rows)
}