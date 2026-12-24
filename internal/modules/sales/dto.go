// Sales module DTOs.

package sales

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CreateSalesItem struct {
	ProductID uuid.UUID       `json:"product_id" validate:"required"`
	Quantity  decimal.Decimal `json:"quantity" validate:"required"`
	UnitPrice decimal.Decimal `json:"unit_price" validate:"required"`
}

type CreateSalesRequest struct {
	WarehouseID  uuid.UUID          `json:"warehouse_id" validate:"required"`
	CustomerName string             `json:"customer_name" validate:"required,min=2,max=255"`
	Items        []CreateSalesItem  `json:"items" validate:"required,min=1,dive"`
}