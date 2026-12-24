// Purchase module database operations.

package purchases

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

func (r *Repository) Create(po *domain.PurchaseOrder) error {
	return r.DB.Create(po).Error
}

func (r *Repository) List(tenantID uuid.UUID) ([]domain.PurchaseOrder, error) {
	var items []domain.PurchaseOrder
	err := r.DB.Where("tenant_id = ?", tenantID).
		Preload("Items").
		Order("created_at DESC").
		Find(&items).Error
	return items, err
}

func (r *Repository) Get(tenantID, id uuid.UUID) (*domain.PurchaseOrder, error) {
	var po domain.PurchaseOrder
	if err := r.DB.Preload("Items").
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&po).Error; err != nil {
		return nil, err
	}
	return &po, nil
}

func (r *Repository) UpdateStatus(id uuid.UUID, from, to string) (int64, error) {
	res := r.DB.Model(&domain.PurchaseOrder{}).
		Where("id = ? AND status = ?", id, from).
		Update("status", to)
	return res.RowsAffected, res.Error
}

func (r *Repository) CreateReceipt(receipt *domain.GoodsReceipt) error {
	return r.DB.Create(receipt).Error
}

func (r *Repository) UpdateItemReceived(itemID uuid.UUID, received interface{}) error {
	return r.DB.Model(&domain.PurchaseOrderItem{}).
		Where("id = ?", itemID).
		Update("received_quantity", received).Error
}