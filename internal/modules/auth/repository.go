// Auth module database operations.

package auth

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/yourusername/inventory-management-api/internal/domain"
)

type Repository struct {
	DB *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) CreateTenant(t *domain.Tenant) error {
	return r.DB.Create(t).Error
}

func (r *Repository) FindTenantBySlug(slug string) (*domain.Tenant, error) {
	var t domain.Tenant
	if err := r.DB.Where("slug = ?", slug).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repository) FindUserByEmail(email string) (*domain.User, error) {
	var u domain.User
	if err := r.DB.Preload("Role").Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) CreateUser(u *domain.User) error {
	return r.DB.Create(u).Error
}

func (r *Repository) FindRoleByName(tenantID uuid.UUID, name string) (*domain.Role, error) {
	var role domain.Role
	if err := r.DB.Where("tenant_id = ? AND name = ?", tenantID, name).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *Repository) SaveRefreshToken(rt *domain.RefreshToken) error {
	return r.DB.Create(rt).Error
}

func (r *Repository) FindRefreshToken(userID uuid.UUID, hash string) (*domain.RefreshToken, error) {
	var rt domain.RefreshToken
	if err := r.DB.Where("user_id = ? AND token_hash = ? AND revoked = false", userID, hash).First(&rt).Error; err != nil {
		return nil, err
	}
	return &rt, nil
}

func (r *Repository) RevokeRefreshToken(id uuid.UUID) error {
	return r.DB.Model(&domain.RefreshToken{}).Where("id = ?", id).Update("revoked", true).Error
}

func (r *Repository) FindUserByID(id uuid.UUID) (*domain.User, error) {
	var u domain.User
	if err := r.DB.Preload("Role").First(&u, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) UpdatePassword(userID uuid.UUID, hash string) error {
	return r.DB.Model(&domain.User{}).Where("id = ?", userID).Update("password_hash", hash).Error
}

func (r *Repository) FindTenantByID(id uuid.UUID) (*domain.Tenant, error) {
	var t domain.Tenant
	if err := r.DB.First(&t, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &t, nil
}