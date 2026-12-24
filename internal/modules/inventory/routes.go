// Inventory route registration.

package inventory

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	i := g.Group("/inventory")
	i.GET("/balances", h.ListBalances)
	i.GET("/transactions", h.ListTransactions)
	i.GET("/low-stock", h.LowStock)
	i.POST("/reserve", h.Reserve)
	i.POST("/release", h.Release)
}