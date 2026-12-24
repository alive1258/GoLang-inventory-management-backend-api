// Product module database operations.

package products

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

func (r *Repository) Create(p *domain.Product) error {
	return r.DB.Create(p).Error
}

func (r *Repository) SKUExists(tenantID uuid.UUID, sku string) (bool, error) {
	var count int64
	err := r.DB.Model(&domain.Product{}).
		Where("tenant_id = ? AND sku = ?", tenantID, sku).
		Count(&count).Error
	return count > 0, err
}

func (r *Repository) List(tenantID uuid.UUID, page, limit int) ([]domain.Product, int64, error) {
	var items []domain.Product
	var total int64
	q := r.DB.Model(&domain.Product{}).
		Where("tenant_id = ? AND is_active = true", tenantID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Offset((page - 1) * limit).
		Limit(limit).
		Order("created_at DESC").
		Find(&items).Error
	return items, total, err
}

func (r *Repository) Get(tenantID, id uuid.UUID) (*domain.Product, error) {
	var p domain.Product
	if err := r.DB.Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) Update(tenantID, id uuid.UUID, updates map[string]interface{}) error {
	res := r.DB.Model(&domain.Product{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *Repository) Archive(tenantID, id uuid.UUID) error {
	res := r.DB.Model(&domain.Product{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Update("is_active", false)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *Repository) Stock(tenantID, productID uuid.UUID) ([]domain.InventoryStock, error) {
	var stocks []domain.InventoryStock
	err := r.DB.Where("tenant_id = ? AND product_id = ?", tenantID, productID).
		Find(&stocks).Error
	return stocks, err
}

func (r *Repository) Transactions(tenantID, productID uuid.UUID, limit int) ([]domain.InventoryTransaction, error) {
	var txs []domain.InventoryTransaction
	err := r.DB.Where("tenant_id = ? AND product_id = ?", tenantID, productID).
		Order("created_at DESC").
		Limit(limit).
		Find(&txs).Error
	return txs, err
}