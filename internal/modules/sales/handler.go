// Sales HTTP handlers.

package sales

import (
	"github.com/google/uuid"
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

func (h *Handler) Create(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	var req CreateSalesRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}
	so, err := h.Service.Create(tenantID, req, middleware.UserID(c))
	if err != nil {
		return response.Conflict(c, "CREATE_FAILED", err.Error(), "")
	}
	return response.Created(c, "sales order created", so)
}

func (h *Handler) List(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	items, err := h.Service.List(tenantID)
	if err != nil {
		return response.Internal(c, "failed to list sales orders")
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
	so, err := h.Service.Get(tenantID, id)
	if err != nil {
		return response.NotFound(c, "sales order not found")
	}
	return response.OK(c, "ok", so)
}

func (h *Handler) Confirm(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid id")
	}
	if err := h.Service.Confirm(tenantID, id); err != nil {
		return response.Conflict(c, "CONFIRM_FAILED", err.Error(), "")
	}
	return response.OK(c, "sales order confirmed", nil)
}

func (h *Handler) Fulfill(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid id")
	}
	if err := h.Service.Fulfill(tenantID, id, middleware.UserID(c)); err != nil {
		return response.Conflict(c, "FULFILL_FAILED", err.Error(), "")
	}
	return response.OK(c, "sales order fulfilled", nil)
}

func (h *Handler) Cancel(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid id")
	}
	if err := h.Service.Cancel(tenantID, id); err != nil {
		return response.Conflict(c, "CANCEL_FAILED", err.Error(), "")
	}
	return response.OK(c, "sales order cancelled", nil)
}