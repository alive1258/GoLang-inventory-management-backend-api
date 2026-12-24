// Product, Category and Unit entities.
// Products are soft-deleted; never hard-delete products with inventory history.

package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Category struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID  uuid.UUID  `gorm:"type:uuid;index;not null" json:"tenant_id"`
	Name      string     `gorm:"size:255;not null" json:"name"`
	ParentID  *uuid.UUID `gorm:"type:uuid;index" json:"parent_id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func (c *Category) BeforeCreate(*gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

type Unit struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID  uuid.UUID `gorm:"type:uuid;index;not null" json:"tenant_id"`
	Name      string    `gorm:"size:100;not null" json:"name"`
	Symbol    string    `gorm:"size:20;not null" json:"symbol"`
	CreatedAt time.Time `json:"created_at"`
}

func (u *Unit) BeforeCreate(*gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

type Product struct {
	ID           uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID     uuid.UUID       `gorm:"type:uuid;index;not null" json:"tenant_id"`
	SKU          string          `gorm:"size:100;not null;uniqueIndex:idx_tenant_sku" json:"sku"`
	Barcode      string          `gorm:"size:100;index" json:"barcode"`
	Name         string          `gorm:"size:255;not null" json:"name"`
	Description  string          `gorm:"type:text" json:"description"`
	CategoryID   *uuid.UUID      `gorm:"type:uuid;index" json:"category_id"`
	UnitID       *uuid.UUID      `gorm:"type:uuid;index" json:"unit_id"`
	CostPrice    decimal.Decimal `gorm:"type:numeric(18,2);not null;default:0" json:"cost_price"`
	SellingPrice decimal.Decimal `gorm:"type:numeric(18,2);not null;default:0" json:"selling_price"`
	ReorderLevel decimal.Decimal `gorm:"type:numeric(18,3);not null;default:0" json:"reorder_level"`
	IsActive     bool            `gorm:"not null;default:true" json:"is_active"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	DeletedAt    gorm.DeletedAt  `gorm:"index" json:"-"`
}

func (p *Product) BeforeCreate(*gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}