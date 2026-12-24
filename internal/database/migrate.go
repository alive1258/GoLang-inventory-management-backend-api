// Auto-migration runner.
// Calls GORM AutoMigrate for every domain entity.
// NOTE: For production, prefer versioned SQL migrations in /migrations.

package database

import (
	"gorm.io/gorm"

	"github.com/yourusername/inventory-management-api/internal/domain"
)

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&domain.Tenant{},
		&domain.Role{},
		&domain.Permission{},
		&domain.User{},
		&domain.RefreshToken{},
		&domain.Category{},
		&domain.Unit{},
		&domain.Product{},
		&domain.Supplier{},
		&domain.Warehouse{},
		&domain.WarehouseLocation{},
		&domain.InventoryStock{},
		&domain.InventoryTransaction{},
		&domain.StockTransfer{},
		&domain.StockTransferItem{},
		&domain.PurchaseOrder{},
		&domain.PurchaseOrderItem{},
		&domain.GoodsReceipt{},
		&domain.GoodsReceiptItem{},
		&domain.SalesOrder{},
		&domain.SalesOrderItem{},
		&domain.StockAdjustment{},
		&domain.StockAdjustmentItem{},
		&domain.AuditLog{},
	)
}