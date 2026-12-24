// Purchase route registration.

package purchases

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	p := g.Group("/purchases")
	p.POST("", h.Create)
	p.GET("", h.List)
	p.GET("/:id", h.Get)
	p.POST("/:id/submit", h.Submit)
	p.POST("/:id/approve", h.Approve)
	p.POST("/:id/receive", h.Receive)
	p.POST("/:id/cancel", h.Cancel)
}