// Auth route registration.

package auth

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *Handler, authMiddleware echo.MiddlewareFunc) {
	auth := g.Group("/auth")
	auth.POST("/register", h.Register)
	auth.POST("/login", h.Login)
	auth.POST("/refresh", h.Refresh)

	protected := auth.Group("", authMiddleware)
	protected.POST("/logout", h.Logout)
	protected.GET("/me", h.Me)
	protected.PATCH("/change-password", h.ChangePassword)
}