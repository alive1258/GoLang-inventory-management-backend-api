// Warehouse module DTOs.

package warehouses

import "github.com/google/uuid"

type CreateWarehouseRequest struct {
	Name    string `json:"name" validate:"required,min=2,max=255"`
	Code    string `json:"code" validate:"required,min=1,max=50"`
	Address string `json:"address"`
}

type UpdateWarehouseRequest struct {
	Name     *string `json:"name"`
	Address  *string `json:"address"`
	IsActive *bool   `json:"is_active"`
}

type CreateLocationRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
	Code string `json:"code" validate:"required,min=1,max=50"`
}

type WarehouseStockDTO struct {
	ProductID        uuid.UUID `json:"product_id"`
	Quantity         string    `json:"quantity"`
	ReservedQuantity string    `json:"reserved_quantity"`
}