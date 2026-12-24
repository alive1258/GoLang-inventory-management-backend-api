// Category HTTP handlers.

package categories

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
	var req CreateCategoryRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}
	cat, err := h.Service.Create(tenantID, req)
	if err != nil {
		return response.Conflict(c, "CREATE_FAILED", err.Error(), "")
	}
	return response.Created(c, "category created", cat)
}

func (h *Handler) List(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	items, err := h.Service.List(tenantID)
	if err != nil {
		return response.Internal(c, "failed to list categories")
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
		return response.BadRequest(c, "invalid category id")
	}
	cat, err := h.Service.Get(tenantID, id)
	if err != nil {
		return response.NotFound(c, "category not found")
	}
	return response.OK(c, "ok", cat)
}

func (h *Handler) Update(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid category id")
	}
	var req UpdateCategoryRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := h.Service.Update(tenantID, id, req); err != nil {
		return response.Conflict(c, "UPDATE_FAILED", err.Error(), "")
	}
	return response.OK(c, "category updated", nil)
}

func (h *Handler) Delete(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid category id")
	}
	if err := h.Service.Delete(tenantID, id); err != nil {
		return response.Conflict(c, "DELETE_FAILED", err.Error(), "")
	}
	return response.OK(c, "category deleted", nil)
}