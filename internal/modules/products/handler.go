// Product HTTP handlers.

package products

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
}

func NewHandler(s *Service) *Handler {
	return &Handler{Service: s}
}

func (h *Handler) Create(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	var req CreateProductRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}
	p, err := h.Service.Create(tenantID, req)
	if err != nil {
		return response.Conflict(c, "CREATE_FAILED", err.Error(), "")
	}
	return response.Created(c, "product created", p)
}

func (h *Handler) List(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	pg := pagination.FromContext(c)
	items, total, err := h.Service.List(tenantID, pg.Page, pg.Limit)
	if err != nil {
		return response.Internal(c, "failed to list products")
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

func (h *Handler) Get(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid product id")
	}
	p, err := h.Service.Get(tenantID, id)
	if err != nil {
		return response.NotFound(c, "product not found")
	}
	return response.OK(c, "ok", p)
}

func (h *Handler) Update(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid product id")
	}
	var req UpdateProductRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := h.Service.Update(tenantID, id, req); err != nil {
		return response.Conflict(c, "UPDATE_FAILED", err.Error(), "")
	}
	return response.OK(c, "product updated", nil)
}

func (h *Handler) Archive(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid product id")
	}
	if err := h.Service.Archive(tenantID, id); err != nil {
		return response.NotFound(c, err.Error())
	}
	return response.OK(c, "product archived", nil)
}

func (h *Handler) Stock(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid product id")
	}
	stocks, err := h.Service.Stock(tenantID, id)
	if err != nil {
		return response.Internal(c, "failed to fetch stock")
	}
	return response.OK(c, "ok", stocks)
}

func (h *Handler) Transactions(c echo.Context) error {
	tenantID, err := middleware.TenantID(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid product id")
	}
	txs, err := h.Service.Transactions(tenantID, id, 100)
	if err != nil {
		return response.Internal(c, "failed to fetch transactions")
	}
	return response.OK(c, "ok", txs)
}