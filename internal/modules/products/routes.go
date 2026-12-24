// Product route registration.

package products

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	p := g.Group("/products")
	p.POST("", h.Create)
	p.GET("", h.List)
	p.GET("/:id", h.Get)
	p.PATCH("/:id", h.Update)
	p.DELETE("/:id", h.Archive)
	p.GET("/:id/stock", h.Stock)
	p.GET("/:id/transactions", h.Transactions)
}