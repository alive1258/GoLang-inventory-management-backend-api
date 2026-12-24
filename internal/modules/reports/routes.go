// Reports route registration.

package reports

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler) {
	r := g.Group("/reports")
	r.GET("/dashboard", h.Dashboard)
	r.GET("/low-stock", h.LowStock)
	r.GET("/stock-valuation", h.Valuation)
	r.GET("/stock-movement", h.Movement)
	r.GET("/transactions", h.Transactions)
}