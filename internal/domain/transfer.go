// StockTransfer and StockTransferItem entities.
// Lifecycle: DRAFT → APPROVED → IN_TRANSIT → RECEIVED (or CANCELLED).

package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

const (
	TransferDraft      = "DRAFT"
	TransferApproved   = "APPROVED"
	TransferInTransit  = "IN_TRANSIT"
	TransferReceived   = "RECEIVED"
	TransferCancelled  = "CANCELLED"
)

type StockTransfer struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID        uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	FromWarehouseID uuid.UUID `gorm:"type:uuid;index;not null" json:"from_warehouse_id"`
	ToWarehouseID   uuid.UUID `gorm:"type:uuid;index;not null" json:"to_warehouse_id"`
	Status          string    `gorm:"size:30;not null;default:DRAFT" json:"status"`
	Notes           string    `gorm:"type:text" json:"notes"`
	Items           []StockTransferItem `gorm:"foreignKey:TransferID" json:"items,omitempty"`
	CreatedBy       *uuid.UUID `gorm:"type:uuid" json:"created_by"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (t *StockTransfer) BeforeCreate(*gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

type StockTransferItem struct {
	ID         uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	TransferID uuid.UUID       `gorm:"type:uuid;index;not null" json:"transfer_id"`
	ProductID  uuid.UUID       `gorm:"type:uuid;index;not null" json:"product_id"`
	Quantity   decimal.Decimal `gorm:"type:numeric(18,3);not null" json:"quantity"`
	ReceivedQuantity decimal.Decimal `gorm:"type:numeric(18,3);not null;default:0" json:"received_quantity"`
}

func (i *StockTransferItem) BeforeCreate(*gorm.DB) error {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	return nil
}