// Supplier module database operations.

package suppliers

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

func (r *Repository) Create(sup *domain.Supplier) error {
	return r.DB.Create(sup).Error
}

func (r *Repository) List(tenantID uuid.UUID) ([]domain.Supplier, error) {
	var items []domain.Supplier
	err := r.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&items).Error
	return items, err
}

func (r *Repository) Get(tenantID, id uuid.UUID) (*domain.Supplier, error) {
	var sup domain.Supplier
	if err := r.DB.Where("tenant_id = ? AND id = ?", tenantID, id).First(&sup).Error; err != nil {
		return nil, err
	}
	return &sup, nil
}

func (r *Repository) Update(tenantID, id uuid.UUID, updates map[string]interface{}) error {
	return r.DB.Model(&domain.Supplier{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Updates(updates).Error
}

func (r *Repository) Archive(tenantID, id uuid.UUID) error {
	return r.DB.Model(&domain.Supplier{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Update("is_active", false).Error
}

func (r *Repository) Purchases(tenantID, supplierID uuid.UUID) ([]domain.PurchaseOrder, error) {
	var items []domain.PurchaseOrder
	err := r.DB.Where("tenant_id = ? AND supplier_id = ?", tenantID, supplierID).
		Order("created_at DESC").
		Find(&items).Error
	return items, err
}