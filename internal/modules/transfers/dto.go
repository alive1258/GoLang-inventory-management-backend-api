// Transfer module DTOs.

package transfers

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CreateTransferItem struct {
	ProductID uuid.UUID       `json:"product_id" validate:"required"`
	Quantity  decimal.Decimal `json:"quantity" validate:"required"`
}

type CreateTransferRequest struct {
	FromWarehouseID uuid.UUID            `json:"from_warehouse_id" validate:"required"`
	ToWarehouseID   uuid.UUID            `json:"to_warehouse_id" validate:"required"`
	Notes           string               `json:"notes"`
	Items           []CreateTransferItem `json:"items" validate:"required,min=1,dive"`
}

type ReceiveTransferItem struct {
	ProductID        uuid.UUID       `json:"product_id" validate:"required"`
	ReceivedQuantity decimal.Decimal `json:"received_quantity" validate:"required"`
}

type ReceiveTransferRequest struct {
	Items []ReceiveTransferItem `json:"items" validate:"required,min=1,dive"`
}