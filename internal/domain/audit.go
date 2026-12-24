// AuditLog entity — records who did what and when.

package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuditLog struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID  uuid.UUID  `gorm:"type:uuid;index;not null" json:"tenant_id"`
	UserID    *uuid.UUID `gorm:"type:uuid;index" json:"user_id"`
	Action    string     `gorm:"size:100;not null" json:"action"`
	Entity    string     `gorm:"size:100;not null" json:"entity"`
	EntityID  *uuid.UUID `gorm:"type:uuid" json:"entity_id"`
	Details   string     `gorm:"type:text" json:"details"`
	CreatedAt time.Time  `json:"created_at"`
}

func (a *AuditLog) BeforeCreate(*gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}