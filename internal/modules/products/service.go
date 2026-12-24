// Warehouse CRUD service.

package warehouses

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/yourusername/inventory-management-api/internal/domain"
)

type Service struct { DB *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{DB: db} }

func (s *Service) Create(tenantID uuid.UUID, w *domain.Warehouse) error {
	w.TenantID = tenantID
	var count int64
	s.DB.Model(&domain.Warehouse{}).Where("tenant_id = ? AND code = ?", tenantID, w.Code).Count(&count)
	if count > 0 {
		return errors.New("warehouse code already exists")
	}
	return s.DB.Create(w).Error
}

func (s *Service) List(tenantID uuid.UUID) ([]domain.Warehouse, error) {
	var items []domain.Warehouse
	err := s.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&items).Error
	return items, err
}

func (s *Service) Get(tenantID, id uuid.UUID) (*domain.Warehouse, error) {
	var w domain.Warehouse
	if err := s.DB.Where("tenant_id = ? AND id = ?", tenantID, id).First(&w).Error; err != nil {
		return nil, err
	}
	return &w, nil
}

func (s *Service) Stock(tenantID, warehouseID uuid.UUID) ([]domain.InventoryStock, error) {
	var stocks []domain.InventoryStock
	err := s.DB.Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).Find(&stocks).Error
	return stocks, err
}