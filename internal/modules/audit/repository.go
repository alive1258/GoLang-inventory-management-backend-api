// Audit module database operations.

package audit

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/yourusername/inventory-management-api/internal/domain"
)

type Repository struct {
	DB *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) Create(log *domain.AuditLog) error {
	return r.DB.Create(log).Error
}

func (r *Repository) List(tenantID uuid.UUID, page, limit int) ([]domain.AuditLog, int64, error) {
	var items []domain.AuditLog
	var total int64
	q := r.DB.Model(&domain.AuditLog{}).Where("tenant_id = ?", tenantID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Offset((page - 1) * limit).Limit(limit).
		Order("created_at DESC").Find(&items).Error
	return items, total, err
}

func (r *Repository) ListByEntity(tenantID uuid.UUID, entity string, entityID uuid.UUID) ([]domain.AuditLog, error) {
	var items []domain.AuditLog
	err := r.DB.Where("tenant_id = ? AND entity = ? AND entity_id = ?",
		tenantID, entity, entityID).
		Order("created_at DESC").
		Find(&items).Error
	return items, err
}