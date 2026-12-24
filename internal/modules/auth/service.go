// Auth service — registration, login, refresh, logout, me, change password.

package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/yourusername/inventory-management-api/config"
	"github.com/yourusername/inventory-management-api/internal/domain"
	"github.com/yourusername/inventory-management-api/internal/pkg/jwt"
)

type Service struct {
	Repo *Repository
	Cfg  *config.Config
}

func NewService(repo *Repository, cfg *config.Config) *Service {
	return &Service{Repo: repo, Cfg: cfg}
}

func (s *Service) Register(req RegisterRequest) (*AuthResponse, error) {
	// Validate unique email.
	if _, err := s.Repo.FindUserByEmail(req.Email); err == nil {
		return nil, errors.New("email already registered")
	}

	// Hash password.
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), s.Cfg.BCryptCost)
	if err != nil {
		return nil, err
	}

	tenant := &domain.Tenant{Name: req.TenantName, Slug: req.TenantSlug, IsActive: true}

	user := &domain.User{
		Name:         req.FullName,
		Email:        req.Email,
		PasswordHash: string(hash),
		IsActive:     true,
	}

	err = s.Repo.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(tenant).Error; err != nil {
			return err
		}
		// Find or create default admin role for this tenant.
		var role domain.Role
		if err := tx.Where("tenant_id = ? AND name = ?", tenant.ID, "Super Admin").First(&role).Error; err != nil {
			role = domain.Role{TenantID: tenant.ID, Name: "Super Admin", Description: "Full access"}
			if err := tx.Create(&role).Error; err != nil {
				return err
			}
		}
		user.TenantID = tenant.ID
		user.RoleID = role.ID
		return tx.Create(user).Error
	})
	if err != nil {
		return nil, err
	}

	return s.issueTokens(user, "Super Admin")
}

func (s *Service) Login(req LoginRequest) (*AuthResponse, error) {
	user, err := s.Repo.FindUserByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	if !user.IsActive {
		return nil, errors.New("account disabled")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}
	roleName := ""
	if user.Role != nil {
		roleName = user.Role.Name
	}
	return s.issueTokens(user, roleName)
}

func (s *Service) Refresh(refreshToken string) (*AuthResponse, error) {
	hash := hashToken(refreshToken)
	var rt domain.RefreshToken
	if err := s.Repo.DB.Where("token_hash = ? AND revoked = false", hash).First(&rt).Error; err != nil {
		return nil, errors.New("invalid refresh token")
	}
	if time.Now().After(rt.ExpiresAt) {
		return nil, errors.New("refresh token expired")
	}
	user, err := s.Repo.FindUserByID(rt.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}
	// Rotate: revoke old token.
	_ = s.Repo.RevokeRefreshToken(rt.ID)
	roleName := ""
	if user.Role != nil {
		roleName = user.Role.Name
	}
	return s.issueTokens(user, roleName)
}

func (s *Service) Logout(userID uuid.UUID) error {
	return s.Repo.DB.Model(&domain.RefreshToken{}).
		Where("user_id = ?", userID).
		Update("revoked", true).Error
}

func (s *Service) Me(userID uuid.UUID) (*UserDTO, error) {
	u, err := s.Repo.FindUserByID(userID)
	if err != nil {
		return nil, err
	}
	dto := &UserDTO{
		ID:       u.ID,
		TenantID: u.TenantID,
		Name:     u.Name,
		Email:    u.Email,
		RoleID:   u.RoleID,
	}
	if u.Role != nil {
		dto.RoleName = u.Role.Name
	}
	return dto, nil
}

func (s *Service) ChangePassword(userID uuid.UUID, req ChangePasswordRequest) error {
	u, err := s.Repo.FindUserByID(userID)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		return errors.New("current password is incorrect")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), s.Cfg.BCryptCost)
	if err != nil {
		return err
	}
	return s.Repo.UpdatePassword(userID, string(hash))
}

func (s *Service) issueTokens(user *domain.User, roleName string) (*AuthResponse, error) {
	access, err := jwt.GenerateAccessToken(
		s.Cfg.JWTSecret, s.Cfg.AccessTokenTTL,
		user.ID, user.TenantID, user.RoleID, roleName,
	)
	if err != nil {
		return nil, err
	}

	// Create refresh token (random opaque token stored hashed).
	rawRefresh := uuid.NewString() + uuid.NewString()
	hash := hashToken(rawRefresh)
	rt := &domain.RefreshToken{
		UserID:    user.ID,
		TokenHash: hash,
		ExpiresAt: time.Now().Add(s.Cfg.RefreshTokenTTL),
	}
	if err := s.Repo.SaveRefreshToken(rt); err != nil {
		return nil, err
	}

	return &AuthResponse{
		AccessToken:  access,
		RefreshToken: rawRefresh,
		User: UserDTO{
			ID:       user.ID,
			TenantID: user.TenantID,
			Name:     user.Name,
			Email:    user.Email,
			RoleID:   user.RoleID,
			RoleName: roleName,
		},
	}, nil
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// ensure fmt imported for potential error messages
var _ = fmt.Sprintf