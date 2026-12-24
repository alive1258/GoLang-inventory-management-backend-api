// Reports service — dashboard, valuation, movement, low stock.

package reports

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/yourusername/inventory-management-api/internal/domain"
)

type Service struct { DB *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{DB: db} }

// LowStockReport returns products where quantity <= reorder_level for a warehouse.
func (s *Service) LowStock(tenantID uuid.UUID) ([]LowStockRow, error) {
	var rows []LowStockRow
	err := s.DB.Raw(`
		SELECT
			s.product_id,
			s.warehouse_id,
			p.name AS product_name,
			p.sku,
			s.quantity,
			p.reorder_level
		FROM inventory_stocks s
		JOIN products p ON p.id = s.product_id
		WHERE s.tenant_id = ?
		  AND s.quantity <= p.reorder_level
		ORDER BY p.name
	`, tenantID).Scan(&rows).Error
	return rows, err
}

// StockValuation computes total cost value and selling value per warehouse.
func (s *Service) StockValuation(tenantID uuid.UUID) ([]ValuationRow, error) {
	var rows []ValuationRow
	err := s.DB.Raw(`
		SELECT
			s.warehouse_id,
			w.name AS warehouse_name,
			SUM(s.quantity * p.cost_price) AS cost_value,
			SUM(s.quantity * p.selling_price) AS selling_value
		FROM inventory_stocks s
		JOIN products p ON p.id = s.product_id
		JOIN warehouses w ON w.id = s.warehouse_id
		WHERE s.tenant_id = ?
		GROUP BY s.warehouse_id, w.name
	`, tenantID).Scan(&rows).Error
	return rows, err
}

// StockMovement returns aggregated movement per day for the last N days.
func (s *Service) StockMovement(tenantID uuid.UUID, days int) ([]MovementRow, error) {
	since := time.Now().AddDate(0, 0, -days)
	var rows []MovementRow
	err := s.DB.Raw(`
		SELECT
			DATE(created_at) AS day,
			transaction_type,
			SUM(quantity) AS total_quantity
		FROM inventory_transactions
		WHERE tenant_id = ? AND created_at >= ?
		GROUP BY DATE(created_at), transaction_type
		ORDER BY day
	`, tenantID, since).Scan(&rows).Error
	return rows, err
}

// DashboardSummary returns total products, warehouses, stock value, low stock count.
func (s *Service) DashboardSummary(tenantID uuid.UUID) (*DashboardSummary, error) {
	summary := &DashboardSummary{}
	_ = s.DB.Model(&domain.Product{}).Where("tenant_id = ? AND is_active = true", tenantID).Count(&summary.TotalProducts)
	_ = s.DB.Model(&domain.Warehouse{}).Where("tenant_id = ? AND is_active = true", tenantID).Count(&summary.TotalWarehouses)
	_ = s.DB.Model(&domain.InventoryStock{}).Where("tenant_id = ?", tenantID).Count(&summary.TotalStockRecords)

	var totalValue decimal.Decimal
	_ = s.DB.Raw(`
		SELECT COALESCE(SUM(s.quantity * p.cost_price), 0)
		FROM inventory_stocks s
		JOIN products p ON p.id = s.product_id
		WHERE s.tenant_id = ?
	`, tenantID).Scan(&totalValue)
	summary.TotalStockValue = totalValue

	lowStock, _ := s.LowStock(tenantID)
	summary.LowStockCount = len(lowStock)

	return summary, nil
}

// TransactionHistory returns recent transactions for the tenant.
func (s *Service) TransactionHistory(tenantID uuid.UUID, limit int) ([]domain.InventoryTransaction, error) {
	var txs []domain.InventoryTransaction
	err := s.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Find(&txs).Error
	return txs, err
}