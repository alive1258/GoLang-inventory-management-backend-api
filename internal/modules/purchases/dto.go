// Purchase module DTOs.

package purchases

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CreatePurchaseItem struct {
	ProductID uuid.UUID       `json:"product_id" validate:"required"`
	Quantity  decimal.Decimal `json:"quantity" validate:"required"`
	UnitPrice decimal.Decimal `json:"unit_price" validate:"required"`
}

type CreatePurchaseRequest struct {
	SupplierID  uuid.UUID             `json:"supplier_id" validate:"required"`
	WarehouseID uuid.UUID             `json:"warehouse_id" validate:"required"`
	Notes       string                `json:"notes"`
	Items       []CreatePurchaseItem  `json:"items" validate:"required,min=1,dive"`
}

type ReceiveItemRequest struct {
	ProductID uuid.UUID       `json:"product_id" validate:"required"`
	Quantity  decimal.Decimal `json:"quantity" validate:"required"`
	UnitCost  decimal.Decimal `json:"unit_cost"`
}

type ReceivePurchaseRequest struct {
	Notes string                `json:"notes"`
	Items []ReceiveItemRequest  `json:"items" validate:"required,min=1,dive"`
}