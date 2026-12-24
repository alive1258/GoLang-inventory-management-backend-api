// Inventory module database queries (read side + reservation helpers).

package inventory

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

func (r *Repository) ListBalances(tenantID uuid.UUID, page, limit int) ([]domain.InventoryStock, int64, error) {
	var items []domain.InventoryStock
	var total int64
	q := r.DB.Model(&domain.InventoryStock{}).Where("tenant_id = ?", tenantID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Offset((page - 1) * limit).Limit(limit).
		Order("updated_at DESC").Find(&items).Error
	return items, total, err
}

func (r *Repository) GetBalance(tenantID, productID, warehouseID uuid.UUID) (*domain.InventoryStock, error) {
	var s domain.InventoryStock
	if err := r.DB.Where("tenant_id = ? AND product_id = ? AND warehouse_id = ?",
		tenantID, productID, warehouseID).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *Repository) ListTransactions(tenantID uuid.UUID, page, limit int) ([]domain.InventoryTransaction, int64, error) {
	var items []domain.InventoryTransaction
	var total int64
	q := r.DB.Model(&domain.InventoryTransaction{}).Where("tenant_id = ?", tenantID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Offset((page - 1) * limit).Limit(limit).
		Order("created_at DESC").Find(&items).Error
	return items, total, err
}

func (r *Repository) LowStock(tenantID uuid.UUID) ([]domain.InventoryStock, error) {
	var items []domain.InventoryStock
	err := r.DB.Raw(`
		SELECT s.*
		FROM inventory_stocks s
		JOIN products p ON p.id = s.product_id
		WHERE s.tenant_id = ?
		  AND s.quantity <= p.reorder_level
		ORDER BY p.name
	`, tenantID).Scan(&items).Error
	return items, err
}

// Reserve atomically increments reserved_quantity if available stock allows it.
func (r *Repository) Reserve(tenantID, productID, warehouseID uuid.UUID, qty interface{}) error {
	return r.DB.Model(&domain.InventoryStock{}).
		Where(`
			tenant_id = ? AND product_id = ? AND warehouse_id = ?
			AND quantity - reserved_quantity >= ?
		`, tenantID, productID, warehouseID, qty).
		UpdateColumn("reserved_quantity", gorm.Expr("reserved_quantity + ?", qty)).Error
}

// Release decrements reserved_quantity.
func (r *Repository) Release(tenantID, productID, warehouseID uuid.UUID, qty interface{}) error {
	return r.DB.Model(&domain.InventoryStock{}).
		Where("tenant_id = ? AND product_id = ? AND warehouse_id = ?",
			tenantID, productID, warehouseID).
		Where("reserved_quantity >= ?", qty).
		UpdateColumn("reserved_quantity", gorm.Expr("reserved_quantity - ?", qty)).Error
}