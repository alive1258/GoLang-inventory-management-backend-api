// Supplier HTTP handlers.

package suppliers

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
	tenantID, _ := middleware.TenantID(c)
	var sup domain.Supplier
	if err := c.Bind(&sup); err != nil {
		return response.BadRequest(c, "invalid body")
	}
	if err := h.Service.Create(tenantID, &sup); err != nil {
		return response.Conflict(c, "CREATE_FAILED", err.Error(), "")
	}
	return response.Created(c, "supplier created", sup)
}

func (h *Handler) List(c echo.Context) error {
	tenantID, _ := middleware.TenantID(c)
	items, err := h.Service.List(tenantID)
	if err != nil {
		return response.Internal(c, "failed to list suppliers")
	}
	return response.OK(c, "ok", items)
}

func (h *Handler) Get(c echo.Context) error {
	tenantID, _ := middleware.TenantID(c)
	id, _ := uuid.Parse(c.Param("id"))
	sup, err := h.Service.Get(tenantID, id)
	if err != nil {
		return response.NotFound(c, "supplier not found")
	}
	return response.OK(c, "ok", sup)
}

func (h *Handler) Update(c echo.Context) error {
	tenantID, _ := middleware.TenantID(c)
	id, _ := uuid.Parse(c.Param("id"))
	var updates map[string]interface{}
	if err := c.Bind(&updates); err != nil {
		return response.BadRequest(c, "invalid body")
	}
	if err := h.Service.Update(tenantID, id, updates); err != nil {
		return response.Conflict(c, "UPDATE_FAILED", err.Error(), "")
	}
	return response.OK(c, "supplier updated", nil)
}

func (h *Handler) Archive(c echo.Context) error {
	tenantID, _ := middleware.TenantID(c)
	id, _ := uuid.Parse(c.Param("id"))
	if err := h.Service.Archive(tenantID, id); err != nil {
		return response.Conflict(c, "ARCHIVE_FAILED", err.Error(), "")
	}
	return response.OK(c, "supplier archived", nil)
}