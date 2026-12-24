// Transfer route registration.

package transfers

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	t := g.Group("/transfers")
	t.POST("", h.Create)
	t.GET("", h.List)
	t.GET("/:id", h.Get)
	t.POST("/:id/approve", h.Approve)
	t.POST("/:id/dispatch", h.Dispatch)
	t.POST("/:id/receive", h.Receive)
	t.POST("/:id/cancel", h.Cancel)
}