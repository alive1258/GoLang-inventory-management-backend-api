// PurchaseOrder, PurchaseOrderItem, GoodsReceipt, GoodsReceiptItem entities.
// Lifecycle: DRAFT → SUBMITTED → APPROVED → PARTIALLY_RECEIVED → RECEIVED / CANCELLED.

package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

const (
	PurchaseDraft             = "DRAFT"
	PurchaseSubmitted         = "SUBMITTED"
	PurchaseApproved          = "APPROVED"
	PurchasePartiallyReceived = "PARTIALLY_RECEIVED"
	PurchaseReceived          = "RECEIVED"
	PurchaseCancelled         = "CANCELLED"
)

type PurchaseOrder struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID    uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	SupplierID  uuid.UUID `gorm:"type:uuid;index;not null" json:"supplier_id"`
	WarehouseID uuid.UUID `gorm:"type:uuid;index;not null" json:"warehouse_id"`
	Status      string    `gorm:"size:30;not null;default:DRAFT" json:"status"`
	TotalAmount decimal.Decimal `gorm:"type:numeric(18,2);not null;default:0" json:"total_amount"`
	Notes       string    `gorm:"type:text" json:"notes"`
	Items       []PurchaseOrderItem `gorm:"foreignKey:PurchaseOrderID" json:"items,omitempty"`
	CreatedBy   *uuid.UUID `gorm:"type:uuid" json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (p *PurchaseOrder) BeforeCreate(*gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

type PurchaseOrderItem struct {
	ID              uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	PurchaseOrderID uuid.UUID       `gorm:"type:uuid;index;not null" json:"purchase_order_id"`
	ProductID       uuid.UUID       `gorm:"type:uuid;index;not null" json:"product_id"`
	Quantity        decimal.Decimal `gorm:"type:numeric(18,3);not null" json:"quantity"`
	ReceivedQuantity decimal.Decimal `gorm:"type:numeric(18,3);not null;default:0" json:"received_quantity"`
	UnitPrice       decimal.Decimal `gorm:"type:numeric(18,2);not null" json:"unit_price"`
}

func (i *PurchaseOrderItem) BeforeCreate(*gorm.DB) error {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	return nil
}

type GoodsReceipt struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID        uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	PurchaseOrderID uuid.UUID `gorm:"type:uuid;index;not null" json:"purchase_order_id"`
	ReceivedBy      *uuid.UUID `gorm:"type:uuid" json:"received_by"`
	ReceivedAt      time.Time `json:"received_at"`
	Notes           string    `gorm:"type:text" json:"notes"`
	Items           []GoodsReceiptItem `gorm:"foreignKey:GoodsReceiptID" json:"items,omitempty"`
}

func (g *GoodsReceipt) BeforeCreate(*gorm.DB) error {
	if g.ID == uuid.Nil {
		g.ID = uuid.New()
	}
	return nil
}

type GoodsReceiptItem struct {
	ID             uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	GoodsReceiptID uuid.UUID       `gorm:"type:uuid;index;not null" json:"goods_receipt_id"`
	ProductID      uuid.UUID       `gorm:"type:uuid;index;not null" json:"product_id"`
	Quantity       decimal.Decimal `gorm:"type:numeric(18,3);not null" json:"quantity"`
	UnitCost       decimal.Decimal `gorm:"type:numeric(18,2);not null;default:0" json:"unit_cost"`
}

func (i *GoodsReceiptItem) BeforeCreate(*gorm.DB) error {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	return nil
}