// InventoryStock and InventoryTransaction entities.
// The ledger (InventoryTransaction) is the source of truth.
// InventoryStock is a materialized balance per (product, warehouse).

package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type InventoryStock struct {
	ID               uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID         uuid.UUID       `gorm:"type:uuid;index;not null" json:"tenant_id"`
	ProductID        uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex:idx_product_warehouse" json:"product_id"`
	WarehouseID      uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex:idx_product_warehouse" json:"warehouse_id"`
	Quantity         decimal.Decimal `gorm:"type:numeric(18,3);not null;default:0" json:"quantity"`
	ReservedQuantity decimal.Decimal `gorm:"type:numeric(18,3);not null;default:0" json:"reserved_quantity"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

func (s *InventoryStock) BeforeCreate(*gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

// Transaction types for the inventory ledger.
const (
	TxPurchaseIn     = "PURCHASE_IN"
	TxSaleOut        = "SALE_OUT"
	TxTransferIn     = "TRANSFER_IN"
	TxTransferOut    = "TRANSFER_OUT"
	TxAdjustmentIn   = "ADJUSTMENT_IN"
	TxAdjustmentOut  = "ADJUSTMENT_OUT"
	TxCustomerReturn = "CUSTOMER_RETURN"
	TxSupplierReturn = "SUPPLIER_RETURN"
)

type InventoryTransaction struct {
	ID              uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID        uuid.UUID       `gorm:"type:uuid;index;not null" json:"tenant_id"`
	ProductID       uuid.UUID       `gorm:"type:uuid;index;not null" json:"product_id"`
	WarehouseID     uuid.UUID       `gorm:"type:uuid;index;not null" json:"warehouse_id"`
	TransactionType string          `gorm:"size:30;not null" json:"transaction_type"`
	Quantity        decimal.Decimal `gorm:"type:numeric(18,3);not null" json:"quantity"`
	ReferenceType   string          `gorm:"size:50" json:"reference_type"`
	ReferenceID     *uuid.UUID      `gorm:"type:uuid" json:"reference_id"`
	UnitCost        *decimal.Decimal `gorm:"type:numeric(18,2)" json:"unit_cost"`
	Notes           string          `gorm:"type:text" json:"notes"`
	CreatedBy       *uuid.UUID      `gorm:"type:uuid" json:"created_by"`
	CreatedAt       time.Time       `json:"created_at"`
}

func (t *InventoryTransaction) BeforeCreate(*gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}