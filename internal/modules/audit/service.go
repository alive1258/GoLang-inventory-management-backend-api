// Audit service — records user actions.

package audit

import (
	"encoding/json"

	"github.com/google/uuid"

	"github.com/yourusername/inventory-management-api/internal/domain"
)

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{Repo: repo}
}

func (s *Service) Log(tenantID uuid.UUID, userID *uuid.UUID, action, entity string, entityID *uuid.UUID, details interface{}) {
	var detailsStr string
	if details != nil {
		if b, err := json.Marshal(details); err == nil {
			detailsStr = string(b)
		}
	}
	log := &domain.AuditLog{
		TenantID: tenantID,
		UserID:   userID,
		Action:   action,
		Entity:   entity,
		EntityID: entityID,
		Details:  detailsStr,
	}
	_ = s.Repo.Create(log)
}

func (s *Service) List(tenantID uuid.UUID, page, limit int) ([]domain.AuditLog, int64, error) {
	return s.Repo.List(tenantID, page, limit)
}

func (s *Service) ListByEntity(tenantID uuid.UUID, entity string, entityID uuid.UUID) ([]domain.AuditLog, error) {
	return s.Repo.ListByEntity(tenantID, entity, entityID)
}