// Audit HTTP handlers.

package audit

import (
	"github.com/google/uuid"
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

func (h *Handler) List(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	pg := pagination.FromContext(c)
	items, total, err := h.Service.List(tenantID, pg.Page, pg.Limit)
	if err != nil {
		return response.Internal(c, "failed to list audit logs")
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

func (h *Handler) ListByEntity(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	entity := c.Param("entity")
	entityID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid entity id")
	}
	items, err := h.Service.ListByEntity(tenantID, entity, entityID)
	if err != nil {
		return response.Internal(c, "failed to fetch audit logs")
	}
	return response.OK(c, "ok", items)
}