// Transfer module database operations.

package transfers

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

func (r *Repository) Create(t *domain.StockTransfer) error {
	return r.DB.Create(t).Error
}

func (r *Repository) List(tenantID uuid.UUID) ([]domain.StockTransfer, error) {
	var items []domain.StockTransfer
	err := r.DB.Where("tenant_id = ?", tenantID).
		Preload("Items").
		Order("created_at DESC").
		Find(&items).Error
	return items, err
}

func (r *Repository) Get(tenantID, id uuid.UUID) (*domain.StockTransfer, error) {
	var t domain.StockTransfer
	if err := r.DB.Preload("Items").
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repository) UpdateStatus(id uuid.UUID, from, to string) (int64, error) {
	res := r.DB.Model(&domain.StockTransfer{}).
		Where("id = ? AND status = ?", id, from).
		Update("status", to)
	return res.RowsAffected, res.Error
}