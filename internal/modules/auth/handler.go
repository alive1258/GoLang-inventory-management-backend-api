// Auth module HTTP handlers.

package auth

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/yourusername/inventory-management-api/internal/middleware"
	"github.com/yourusername/inventory-management-api/internal/pkg/response"
)

type Handler struct {
	Service *Service
}

func NewHandler(s *Service) *Handler { return &Handler{Service: s} }

func (h *Handler) Register(c echo.Context) error {
	var req RegisterRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}
	res, err := h.Service.Register(req)
	if err != nil {
		return response.Conflict(c, "REGISTER_FAILED", err.Error(), "")
	}
	return response.Created(c, "registration successful", res)
}

func (h *Handler) Login(c echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}
	res, err := h.Service.Login(req)
	if err != nil {
		return response.Unauthorized(c, err.Error())
	}
	return response.OK(c, "login successful", res)
}

func (h *Handler) Refresh(c echo.Context) error {
	var req RefreshRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	res, err := h.Service.Refresh(req.RefreshToken)
	if err != nil {
		return response.Unauthorized(c, err.Error())
	}
	return response.OK(c, "token refreshed", res)
}

func (h *Handler) Logout(c echo.Context) error {
	uid := middleware.UserID(c)
	if err := h.Service.Logout(uid); err != nil {
		return response.Internal(c, "logout failed")
	}
	return response.OK(c, "logged out", nil)
}

func (h *Handler) Me(c echo.Context) error {
	uid := middleware.UserID(c)
	u, err := h.Service.Me(uid)
	if err != nil {
		return response.NotFound(c, "user not found")
	}
	return response.OK(c, "ok", u)
}

func (h *Handler) ChangePassword(c echo.Context) error {
	var req ChangePasswordRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}
	uid := middleware.UserID(c)
	if err := h.Service.ChangePassword(uid, req); err != nil {
		return response.BadRequest(c, err.Error())
	}
	return response.OK(c, "password changed", nil)
}

// Helper used by other modules.
func parseUUID(s string) (uuid.UUID, error) { return uuid.Parse(s) }

var _ = http.StatusOK