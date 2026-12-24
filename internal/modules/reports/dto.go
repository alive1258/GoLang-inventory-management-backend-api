// Reports module DTOs.

package reports

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type LowStockRow struct {
	ProductID    uuid.UUID       `json:"product_id"`
	WarehouseID  uuid.UUID       `json:"warehouse_id"`
	ProductName  string          `json:"product_name"`
	SKU          string          `json:"sku"`
	Quantity     decimal.Decimal `json:"quantity"`
	ReorderLevel decimal.Decimal `json:"reorder_level"`
}

type ValuationRow struct {
	WarehouseID   uuid.UUID       `json:"warehouse_id"`
	WarehouseName string          `json:"warehouse_name"`
	CostValue     decimal.Decimal `json:"cost_value"`
	SellingValue  decimal.Decimal `json:"selling_value"`
}

type MovementRow struct {
	Day             string          `json:"day"`
	TransactionType string          `json:"transaction_type"`
	TotalQuantity   decimal.Decimal `json:"total_quantity"`
}

type DashboardSummary struct {
	TotalProducts     int64           `json:"total_products"`
	TotalWarehouses   int64           `json:"total_warehouses"`
	TotalStockRecords int64           `json:"total_stock_records"`
	TotalStockValue   decimal.Decimal `json:"total_stock_value"`
	LowStockCount     int             `json:"low_stock_count"`
}