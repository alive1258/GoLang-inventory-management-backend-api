// JWT authentication middleware.
// Extracts Bearer token, validates it, and stores claims in Echo context.

package middleware

import (
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/yourusername/inventory-management-api/internal/pkg/jwt"
	"github.com/yourusername/inventory-management-api/internal/pkg/response"
)

const (
	CtxUserID   = "user_id"
	CtxTenantID = "tenant_id"
	CtxRoleID   = "role_id"
	CtxRole     = "role"
)

func Auth(secret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			header := c.Request().Header.Get("Authorization")
			if header == "" || !strings.HasPrefix(header, "Bearer ") {
				return response.Unauthorized(c, "missing or invalid authorization header")
			}
			tokenString := strings.TrimPrefix(header, "Bearer ")
			claims, err := jwt.ParseToken(secret, tokenString)
			if err != nil {
				return response.Unauthorized(c, "invalid or expired token")
			}
			c.Set(CtxUserID, claims.UserID)
			c.Set(CtxTenantID, claims.TenantID)
			c.Set(CtxRoleID, claims.RoleID)
			c.Set(CtxRole, claims.Role)
			return next(c)
		}
	}
}