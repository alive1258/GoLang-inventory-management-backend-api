// Tenant resolution middleware.
// In a full SaaS you would resolve tenant from subdomain or header.
// Here we use the tenant id embedded in the JWT claims.

package middleware

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/yourusername/inventory-management-api/internal/pkg/response"
)

func TenantID(c echo.Context) (uuid.UUID, error) {
	tid, ok := c.Get(CtxTenantID).(uuid.UUID)
	if !ok || tid == uuid.Nil {
		return uuid.Nil, response.Unauthorized(c, "tenant not found in context")
	}
	return tid, nil
}

func UserID(c echo.Context) uuid.UUID {
	if v, ok := c.Get(CtxUserID).(uuid.UUID); ok {
		return v
	}
	return uuid.Nil
}