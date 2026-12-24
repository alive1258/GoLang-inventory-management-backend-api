// Stock route registration.

package stock

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	s := g.Group("/stock")
	s.POST("/in", h.StockIn)
	s.POST("/out", h.StockOut)
	s.GET("", h.ListStock)
	s.GET("/transactions", h.Transactions)
	s.GET("/low-stock", h.LowStock)
	s.GET("/:product_id", h.GetProductStock)
}