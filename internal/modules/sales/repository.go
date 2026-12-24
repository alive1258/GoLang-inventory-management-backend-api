// Sales module database operations.

package sales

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

func (r *Repository) Create(so *domain.SalesOrder) error {
	return r.DB.Create(so).Error
}

func (r *Repository) List(tenantID uuid.UUID) ([]domain.SalesOrder, error) {
	var items []domain.SalesOrder
	err := r.DB.Where("tenant_id = ?", tenantID).
		Preload("Items").
		Order("created_at DESC").
		Find(&items).Error
	return items, err
}

func (r *Repository) Get(tenantID, id uuid.UUID) (*domain.SalesOrder, error) {
	var so domain.SalesOrder
	if err := r.DB.Preload("Items").
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&so).Error; err != nil {
		return nil, err
	}
	return &so, nil
}

func (r *Repository) UpdateStatus(id uuid.UUID, from, to string) (int64, error) {
	res := r.DB.Model(&domain.SalesOrder{}).
		Where("id = ? AND status = ?", id, from).
		Update("status", to)
	return res.RowsAffected, res.Error
}