// Inventory module DTOs — read-only queries over stock balances and ledger.

package inventory

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type StockBalanceDTO struct {
	ID               uuid.UUID       `json:"id"`
	ProductID        uuid.UUID       `json:"product_id"`
	WarehouseID      uuid.UUID       `json:"warehouse_id"`
	Quantity         decimal.Decimal `json:"quantity"`
	ReservedQuantity decimal.Decimal `json:"reserved_quantity"`
	Available        decimal.Decimal `json:"available"`
}

type TransactionDTO struct {
	ID              uuid.UUID        `json:"id"`
	ProductID       uuid.UUID        `json:"product_id"`
	WarehouseID     uuid.UUID        `json:"warehouse_id"`
	TransactionType string           `json:"transaction_type"`
	Quantity        decimal.Decimal  `json:"quantity"`
	ReferenceType   string           `json:"reference_type"`
	ReferenceID     *uuid.UUID       `json:"reference_id"`
	UnitCost        *decimal.Decimal `json:"unit_cost"`
	Notes           string           `json:"notes"`
	CreatedBy       *uuid.UUID       `json:"created_by"`
	CreatedAt       string           `json:"created_at"`
}

type ReservationRequest struct {
	ProductID   uuid.UUID       `json:"product_id" validate:"required"`
	WarehouseID uuid.UUID       `json:"warehouse_id" validate:"required"`
	Quantity    decimal.Decimal `json:"quantity" validate:"required"`
}