// Product module DTOs.

package products

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CreateProductRequest struct {
	SKU          string          `json:"sku" validate:"required,min=1,max=100"`
	Barcode      string          `json:"barcode"`
	Name         string          `json:"name" validate:"required,min=2,max=255"`
	Description  string          `json:"description"`
	CategoryID   *uuid.UUID      `json:"category_id"`
	UnitID       *uuid.UUID      `json:"unit_id"`
	CostPrice    decimal.Decimal `json:"cost_price"`
	SellingPrice decimal.Decimal `json:"selling_price"`
	ReorderLevel decimal.Decimal `json:"reorder_level"`
}

type UpdateProductRequest struct {
	Barcode      *string          `json:"barcode"`
	Name         *string          `json:"name"`
	Description  *string          `json:"description"`
	CategoryID   *uuid.UUID       `json:"category_id"`
	UnitID       *uuid.UUID       `json:"unit_id"`
	CostPrice    *decimal.Decimal `json:"cost_price"`
	SellingPrice *decimal.Decimal `json:"selling_price"`
	ReorderLevel *decimal.Decimal `json:"reorder_level"`
	IsActive     *bool            `json:"is_active"`
}

type ProductDTO struct {
	ID           uuid.UUID       `json:"id"`
	SKU          string          `json:"sku"`
	Barcode      string          `json:"barcode"`
	Name         string          `json:"name"`
	Description  string          `json:"description"`
	CategoryID   *uuid.UUID      `json:"category_id"`
	UnitID       *uuid.UUID      `json:"unit_id"`
	CostPrice    decimal.Decimal `json:"cost_price"`
	SellingPrice decimal.Decimal `json:"selling_price"`
	ReorderLevel decimal.Decimal `json:"reorder_level"`
	IsActive     bool            `json:"is_active"`
}