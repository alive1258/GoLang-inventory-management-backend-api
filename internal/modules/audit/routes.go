// Audit route registration.

package audit

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	a := g.Group("/audit-logs")
	a.GET("", h.List)
	a.GET("/:entity/:id", h.ListByEntity)
}