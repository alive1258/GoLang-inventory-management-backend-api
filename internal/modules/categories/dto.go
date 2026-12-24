// Category module request/response DTOs.

package categories

import "github.com/google/uuid"

type CreateCategoryRequest struct {
	Name     string     `json:"name" validate:"required,min=2,max=255"`
	ParentID *uuid.UUID `json:"parent_id"`
}

type UpdateCategoryRequest struct {
	Name     *string    `json:"name" validate:"omitempty,min=2,max=255"`
	ParentID *uuid.UUID `json:"parent_id"`
}