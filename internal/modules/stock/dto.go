// Stock module DTOs.

package stock

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type StockRequest struct {
	ProductID   uuid.UUID       `json:"product_id" validate:"required"`
	WarehouseID uuid.UUID       `json:"warehouse_id" validate:"required"`
	Quantity    decimal.Decimal `json:"quantity" validate:"required"`
	Notes       string          `json:"notes"`
}

type StockBalanceDTO struct {
	ProductID        uuid.UUID       `json:"product_id"`
	WarehouseID      uuid.UUID       `json:"warehouse_id"`
	Quantity         decimal.Decimal `json:"quantity"`
	ReservedQuantity decimal.Decimal `json:"reserved_quantity"`
	Available        decimal.Decimal `json:"available"`
}

type AdjustmentRequest struct {
	WarehouseID uuid.UUID `json:"warehouse_id" validate:"required"`
	Reason      string    `json:"reason" validate:"required,min=2,max=255"`
	Items       []AdjustmentItemRequest `json:"items" validate:"required,min=1,dive"`
}

type AdjustmentItemRequest struct {
	ProductID       uuid.UUID       `json:"product_id" validate:"required"`
	CountedQuantity decimal.Decimal `json:"counted_quantity" validate:"required"`
}