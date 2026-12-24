// Sales order service.
// Confirm → Fulfill (deducts stock) → Cancel / Return.

package sales

import (
	"errors"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/yourusername/inventory-management-api/internal/domain"
	"github.com/yourusername/inventory-management-api/internal/modules/stock"
)

type Service struct {
	DB           *gorm.DB
	StockService *stock.Service
}

func NewService(db *gorm.DB, ss *stock.Service) *Service {
	return &Service{DB: db, StockService: ss}
}

func (s *Service) Create(tenantID uuid.UUID, so *domain.SalesOrder, userID uuid.UUID) error {
	so.TenantID = tenantID
	so.Status = domain.SalesDraft
	so.CreatedBy = &userID
	total := decimal.Zero
	for i := range so.Items {
		total = total.Add(so.Items[i].Quantity.Mul(so.Items[i].UnitPrice))
	}
	so.TotalAmount = total
	return s.DB.Create(so).Error
}

func (s *Service) Confirm(tenantID, id uuid.UUID) error {
	return s.DB.Model(&domain.SalesOrder{}).
		Where("tenant_id = ? AND id = ? AND status = ?", tenantID, id, domain.SalesDraft).
		Update("status", domain.SalesConfirmed).Error
}

func (s *Service) Fulfill(tenantID, id, userID uuid.UUID) error {
	var so domain.SalesOrder
	if err := s.DB.Preload("Items").Where("tenant_id = ? AND id = ?", tenantID, id).First(&so).Error; err != nil {
		return err
	}
	if so.Status != domain.SalesConfirmed {
		return errors.New("sales order must be CONFIRMED before fulfilling")
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range so.Items {
			input := stock.StockInput{
				TenantID:      tenantID,
				ProductID:     item.ProductID,
				WarehouseID:   so.WarehouseID,
				Quantity:      item.Quantity,
				ReferenceType: "SALES_ORDER",
				ReferenceID:   &so.ID,
				CreatedBy:     userID,
			}
			if err := s.StockService.StockOut(input); err != nil {
				return err
			}
		}
		return tx.Model(&domain.SalesOrder{}).
			Where("id = ?", so.ID).
			Update("status", domain.SalesFulfilled).Error
	})
}

func (s *Service) Cancel(tenantID, id uuid.UUID) error {
	return s.DB.Model(&domain.SalesOrder{}).
		Where("tenant_id = ? AND id = ? AND status IN ?", tenantID, id,
			[]string{domain.SalesDraft, domain.SalesConfirmed}).
		Update("status", domain.SalesCancelled).Error
}

func (s *Service) List(tenantID uuid.UUID) ([]domain.SalesOrder, error) {
	var items []domain.SalesOrder
	err := s.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&items).Error
	return items, err
}

func (s *Service) Get(tenantID, id uuid.UUID) (*domain.SalesOrder, error) {
	var so domain.SalesOrder
	if err := s.DB.Preload("Items").Where("tenant_id = ? AND id = ?", tenantID, id).First(&so).Error; err != nil {
		return nil, err
	}
	return &so, nil
}