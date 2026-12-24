// Supplier route registration.

package suppliers

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	s := g.Group("/suppliers")
	s.POST("", h.Create)
	s.GET("", h.List)
	s.GET("/:id", h.Get)
	s.PATCH("/:id", h.Update)
	s.DELETE("/:id", h.Archive)
	s.GET("/:id/purchases", h.Purchases)
}