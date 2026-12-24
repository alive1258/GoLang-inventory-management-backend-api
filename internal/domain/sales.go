// SalesOrder, SalesOrderItem, StockAdjustment, StockAdjustmentItem entities.

package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

const (
	SalesDraft     = "DRAFT"
	SalesConfirmed = "CONFIRMED"
	SalesFulfilled = "FULFILLED"
	SalesCancelled = "CANCELLED"
	SalesReturned  = "RETURNED"
)

type SalesOrder struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID     uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	WarehouseID  uuid.UUID `gorm:"type:uuid;index;not null" json:"warehouse_id"`
	CustomerName string    `gorm:"size:255;not null" json:"customer_name"`
	Status       string    `gorm:"size:30;not null;default:DRAFT" json:"status"`
	TotalAmount  decimal.Decimal `gorm:"type:numeric(18,2);not null;default:0" json:"total_amount"`
	Items        []SalesOrderItem `gorm:"foreignKey:SalesOrderID" json:"items,omitempty"`
	CreatedBy    *uuid.UUID `gorm:"type:uuid" json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (s *SalesOrder) BeforeCreate(*gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

type SalesOrderItem struct {
	ID           uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	SalesOrderID uuid.UUID       `gorm:"type:uuid;index;not null" json:"sales_order_id"`
	ProductID    uuid.UUID       `gorm:"type:uuid;index;not null" json:"product_id"`
	Quantity     decimal.Decimal `gorm:"type:numeric(18,3);not null" json:"quantity"`
	UnitPrice    decimal.Decimal `gorm:"type:numeric(18,2);not null" json:"unit_price"`
}

func (i *SalesOrderItem) BeforeCreate(*gorm.DB) error {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	return nil
}

// StockAdjustment — inventory count correction.
type StockAdjustment struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID    uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	WarehouseID uuid.UUID `gorm:"type:uuid;index;not null" json:"warehouse_id"`
	Reason      string    `gorm:"size:255;not null" json:"reason"`
	Status      string    `gorm:"size:30;not null;default:DRAFT" json:"status"`
	Items       []StockAdjustmentItem `gorm:"foreignKey:AdjustmentID" json:"items,omitempty"`
	CreatedBy   *uuid.UUID `gorm:"type:uuid" json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (a *StockAdjustment) BeforeCreate(*gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

type StockAdjustmentItem struct {
	ID              uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	AdjustmentID    uuid.UUID       `gorm:"type:uuid;index;not null" json:"adjustment_id"`
	ProductID       uuid.UUID       `gorm:"type:uuid;index;not null" json:"product_id"`
	CountedQuantity decimal.Decimal `gorm:"type:numeric(18,3);not null" json:"counted_quantity"`
}

func (i *StockAdjustmentItem) BeforeCreate(*gorm.DB) error {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	return nil
}