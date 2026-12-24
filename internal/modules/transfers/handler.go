// Transfer HTTP handlers.

package transfers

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
	var req CreateTransferRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}
	t, err := h.Service.Create(tenantID, req, middleware.UserID(c))
	if err != nil {
		return response.Conflict(c, "CREATE_FAILED", err.Error(), "")
	}
	return response.Created(c, "transfer created", t)
}

func (h *Handler) List(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	items, err := h.Service.List(tenantID)
	if err != nil {
		return response.Internal(c, "failed to list transfers")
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
	t, err := h.Service.Get(tenantID, id)
	if err != nil {
		return response.NotFound(c, "transfer not found")
	}
	return response.OK(c, "ok", t)
}

func (h *Handler) Approve(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid id")
	}
	if err := h.Service.Approve(tenantID, id); err != nil {
		return response.Conflict(c, "APPROVE_FAILED", err.Error(), "")
	}
	return response.OK(c, "transfer approved", nil)
}

func (h *Handler) Dispatch(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid id")
	}
	if err := h.Service.Dispatch(tenantID, id, middleware.UserID(c)); err != nil {
		return response.Conflict(c, "DISPATCH_FAILED", err.Error(), "")
	}
	return response.OK(c, "transfer dispatched", nil)
}

func (h *Handler) Receive(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid id")
	}
	if err := h.Service.Receive(tenantID, id, middleware.UserID(c)); err != nil {
		return response.Conflict(c, "RECEIVE_FAILED", err.Error(), "")
	}
	return response.OK(c, "transfer received", nil)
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
	return response.OK(c, "transfer cancelled", nil)
}