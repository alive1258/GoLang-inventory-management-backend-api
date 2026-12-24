// Category module database operations.

package categories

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

func (r *Repository) Create(c *domain.Category) error {
	return r.DB.Create(c).Error
}

func (r *Repository) List(tenantID uuid.UUID) ([]domain.Category, error) {
	var items []domain.Category
	err := r.DB.Where("tenant_id = ?", tenantID).Order("name ASC").Find(&items).Error
	return items, err
}

func (r *Repository) Get(tenantID, id uuid.UUID) (*domain.Category, error) {
	var c domain.Category
	if err := r.DB.Where("tenant_id = ? AND id = ?", tenantID, id).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) Update(tenantID, id uuid.UUID, updates map[string]interface{}) error {
	return r.DB.Model(&domain.Category{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Updates(updates).Error
}

func (r *Repository) Delete(tenantID, id uuid.UUID) error {
	return r.DB.Where("tenant_id = ? AND id = ?", tenantID, id).
		Delete(&domain.Category{}).Error
}

func (r *Repository) HasProducts(tenantID, id uuid.UUID) (bool, error) {
	var count int64
	err := r.DB.Model(&domain.Product{}).
		Where("tenant_id = ? AND category_id = ?", tenantID, id).
		Count(&count).Error
	return count > 0, err
}