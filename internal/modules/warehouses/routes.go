// Warehouse route registration.

package warehouses

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	w := g.Group("/warehouses")
	w.POST("", h.Create)
	w.GET("", h.List)
	w.GET("/:id", h.Get)
	w.GET("/:id/stock", h.Stock)
}