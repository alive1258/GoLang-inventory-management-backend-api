// Warehouse HTTP handlers.

package warehouses

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/yourusername/inventory-management-api/internal/domain"
	"github.com/yourusername/inventory-management-api/internal/middleware"
	"github.com/yourusername/inventory-management-api/internal/pkg/response"
)

type Handler struct { Service *Service }

func NewHandler(s *Service) *Handler { return &Handler{Service: s} }

func (h *Handler) Create(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	var w domain.Warehouse
	if err := c.Bind(&w); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := h.Service.Create(tenantID, &w); err != nil {
		return response.Conflict(c, "CREATE_FAILED", err.Error(), "")
	}
	return response.Created(c, "warehouse created", w)
}

func (h *Handler) List(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	items, err := h.Service.List(tenantID)
	if err != nil {
		return response.Internal(c, "failed to list warehouses")
	}
	return response.OK(c, "ok", items)
}

func (h *Handler) Get(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid id")
	}
	w, err := h.Service.Get(tenantID, id)
	if err != nil {
		return response.NotFound(c, "warehouse not found")
	}
	return response.OK(c, "ok", w)
}

func (h *Handler) Stock(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid id")
	}
	stocks, err := h.Service.Stock(tenantID, id)
	if err != nil {
		return response.Internal(c, "failed to fetch stock")
	}
	return response.OK(c, "ok", stocks)
}