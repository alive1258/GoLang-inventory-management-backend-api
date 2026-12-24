// Warehouse module database operations.

package warehouses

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

func (r *Repository) Create(w *domain.Warehouse) error {
	return r.DB.Create(w).Error
}

func (r *Repository) CodeExists(tenantID uuid.UUID, code string) (bool, error) {
	var count int64
	err := r.DB.Model(&domain.Warehouse{}).
		Where("tenant_id = ? AND code = ?", tenantID, code).
		Count(&count).Error
	return count > 0, err
}

func (r *Repository) List(tenantID uuid.UUID) ([]domain.Warehouse, error) {
	var items []domain.Warehouse
	err := r.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&items).Error
	return items, err
}

func (r *Repository) Get(tenantID, id uuid.UUID) (*domain.Warehouse, error) {
	var w domain.Warehouse
	if err := r.DB.Where("tenant_id = ? AND id = ?", tenantID, id).First(&w).Error; err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *Repository) Update(tenantID, id uuid.UUID, updates map[string]interface{}) error {
	return r.DB.Model(&domain.Warehouse{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Updates(updates).Error
}

func (r *Repository) Stock(tenantID, warehouseID uuid.UUID) ([]domain.InventoryStock, error) {
	var stocks []domain.InventoryStock
	err := r.DB.Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Find(&stocks).Error
	return stocks, err
}

func (r *Repository) LowStock(tenantID, warehouseID uuid.UUID) ([]domain.InventoryStock, error) {
	var stocks []domain.InventoryStock
	err := r.DB.Raw(`
		SELECT s.*
		FROM inventory_stocks s
		JOIN products p ON p.id = s.product_id
		WHERE s.tenant_id = ? AND s.warehouse_id = ?
		  AND s.quantity <= p.reorder_level
	`, tenantID, warehouseID).Scan(&stocks).Error
	return stocks, err
}

func (r *Repository) Transactions(tenantID, warehouseID uuid.UUID, limit int) ([]domain.InventoryTransaction, error) {
	var txs []domain.InventoryTransaction
	err := r.DB.Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Order("created_at DESC").
		Limit(limit).
		Find(&txs).Error
	return txs, err
}

func (r *Repository) CreateLocation(loc *domain.WarehouseLocation) error {
	return r.DB.Create(loc).Error
}