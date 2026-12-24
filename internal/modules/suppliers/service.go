// Supplier CRUD service.

package suppliers

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/yourusername/inventory-management-api/internal/domain"
)

type Service struct { DB *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{DB: db} }

func (s *Service) Create(tenantID uuid.UUID, sup *domain.Supplier) error {
	sup.TenantID = tenantID
	return s.DB.Create(sup).Error
}

func (s *Service) List(tenantID uuid.UUID) ([]domain.Supplier, error) {
	var items []domain.Supplier
	err := s.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&items).Error
	return items, err
}

func (s *Service) Get(tenantID, id uuid.UUID) (*domain.Supplier, error) {
	var sup domain.Supplier
	if err := s.DB.Where("tenant_id = ? AND id = ?", tenantID, id).First(&sup).Error; err != nil {
		return nil, err
	}
	return &sup, nil
}

func (s *Service) Update(tenantID, id uuid.UUID, updates map[string]interface{}) error {
	return s.DB.Model(&domain.Supplier{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Updates(updates).Error
}

func (s *Service) Archive(tenantID, id uuid.UUID) error {
	return s.DB.Model(&domain.Supplier{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Update("is_active", false).Error
}