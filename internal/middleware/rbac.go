// Role-based access control middleware.
// Checks the role name stored in context against allowed roles.

package middleware

import (
	"github.com/labstack/echo/v4"

	"github.com/yourusername/inventory-management-api/internal/pkg/response"
)

func RequireRoles(roles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			role, ok := c.Get(CtxRole).(string)
			if !ok {
				return response.Unauthorized(c, "missing role in context")
			}
			for _, allowed := range roles {
				if role == allowed {
					return next(c)
				}
			}
			return response.Forbidden(c, "you do not have permission for this action")
		}
	}
}