// Sales route registration.

package sales

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	s := g.Group("/sales")
	s.POST("", h.Create)
	s.GET("", h.List)
	s.GET("/:id", h.Get)
	s.POST("/:id/confirm", h.Confirm)
	s.POST("/:id/fulfill", h.Fulfill)
	s.POST("/:id/cancel", h.Cancel)
}