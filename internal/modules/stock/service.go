// Product CRUD service.
// Soft-deletes products; never hard-deletes to preserve inventory history.

package products

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/yourusername/inventory-management-api/internal/domain"
)

type Service struct {
	DB *gorm.DB
}

func NewService(db *gorm.DB) *Service { return &Service{DB: db} }

func (s *Service) Create(tenantID uuid.UUID, p *domain.Product) error {
	p.TenantID = tenantID
	var count int64
	s.DB.Model(&domain.Product{}).
		Where("tenant_id = ? AND sku = ?", tenantID, p.SKU).
		Count(&count)
	if count > 0 {
		return errors.New("SKU already exists for this tenant")
	}
	return s.DB.Create(p).Error
}

func (s *Service) List(tenantID uuid.UUID, page, limit int) ([]domain.Product, int64, error) {
	var items []domain.Product
	var total int64
	q := s.DB.Model(&domain.Product{}).Where("tenant_id = ? AND is_active = true", tenantID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Offset((page - 1) * limit).Limit(limit).Order("created_at DESC").Find(&items).Error
	return items, total, err
}

func (s *Service) Get(tenantID, id uuid.UUID) (*domain.Product, error) {
	var p domain.Product
	if err := s.DB.Where("tenant_id = ? AND id = ?", tenantID, id).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Service) Update(tenantID, id uuid.UUID, updates map[string]interface{}) error {
	res := s.DB.Model(&domain.Product{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("product not found")
	}
	return nil
}

func (s *Service) Archive(tenantID, id uuid.UUID) error {
	res := s.DB.Model(&domain.Product{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Update("is_active", false)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("product not found")
	}
	return nil
}

func (s *Service) Stock(tenantID, productID uuid.UUID) ([]domain.InventoryStock, error) {
	var stocks []domain.InventoryStock
	err := s.DB.Where("tenant_id = ? AND product_id = ?", tenantID, productID).Find(&stocks).Error
	return stocks, err
}

func (s *Service) Transactions(tenantID, productID uuid.UUID, limit int) ([]domain.InventoryTransaction, error) {
	var txs []domain.InventoryTransaction
	err := s.DB.Where("tenant_id = ? AND product_id = ?", tenantID, productID).
		Order("created_at DESC").Limit(limit).Find(&txs).Error
	return txs, err
}