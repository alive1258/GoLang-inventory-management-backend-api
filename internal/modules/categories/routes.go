// Category route registration.

package categories

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	c := g.Group("/categories")
	c.POST("", h.Create)
	c.GET("", h.List)
	c.GET("/:id", h.Get)
	c.PATCH("/:id", h.Update)
	c.DELETE("/:id", h.Delete)
}