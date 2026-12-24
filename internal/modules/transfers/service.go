// Stock transfer service.
// Lifecycle: DRAFT → APPROVED → IN_TRANSIT → RECEIVED (or CANCELLED).
// Dispatch removes from source; receipt adds to destination.

package transfers

import (
	"errors"

	"github.com/google/uuid"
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

func (s *Service) Create(tenantID uuid.UUID, t *domain.StockTransfer, userID uuid.UUID) error {
	t.TenantID = tenantID
	t.Status = domain.TransferDraft
	t.CreatedBy = &userID
	return s.DB.Create(t).Error
}

func (s *Service) Approve(tenantID, id uuid.UUID) error {
	return s.DB.Model(&domain.StockTransfer{}).
		Where("tenant_id = ? AND id = ? AND status = ?", tenantID, id, domain.TransferDraft).
		Update("status", domain.TransferApproved).Error
}

func (s *Service) Dispatch(tenantID, id, userID uuid.UUID) error {
	var transfer domain.StockTransfer
	if err := s.DB.Preload("Items").Where("tenant_id = ? AND id = ?", tenantID, id).First(&transfer).Error; err != nil {
		return err
	}
	if transfer.Status != domain.TransferApproved {
		return errors.New("transfer must be APPROVED before dispatch")
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range transfer.Items {
			input := stock.StockInput{
				TenantID:      tenantID,
				ProductID:     item.ProductID,
				WarehouseID:   transfer.FromWarehouseID,
				Quantity:      item.Quantity,
				ReferenceType: "TRANSFER",
				ReferenceID:   &transfer.ID,
				CreatedBy:     userID,
			}
			if err := s.StockService.StockOut(input); err != nil {
				return err
			}
		}
		return tx.Model(&domain.StockTransfer{}).
			Where("id = ?", transfer.ID).
			Update("status", domain.TransferInTransit).Error
	})
}

func (s *Service) Receive(tenantID, id, userID uuid.UUID) error {
	var transfer domain.StockTransfer
	if err := s.DB.Preload("Items").Where("tenant_id = ? AND id = ?", tenantID, id).First(&transfer).Error; err != nil {
		return err
	}
	if transfer.Status != domain.TransferInTransit {
		return errors.New("transfer must be IN_TRANSIT before receiving")
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range transfer.Items {
			input := stock.StockInput{
				TenantID:      tenantID,
				ProductID:     item.ProductID,
				WarehouseID:   transfer.ToWarehouseID,
				Quantity:      item.Quantity,
				ReferenceType: "TRANSFER",
				ReferenceID:   &transfer.ID,
				CreatedBy:     userID,
			}
			if err := s.StockService.TransferIn(input); err != nil {
				return err
			}
		}
		return tx.Model(&domain.StockTransfer{}).
			Where("id = ?", transfer.ID).
			Update("status", domain.TransferReceived).Error
	})
}

func (s *Service) Cancel(tenantID, id uuid.UUID) error {
	return s.DB.Model(&domain.StockTransfer{}).
		Where("tenant_id = ? AND id = ? AND status IN ?", tenantID, id,
			[]string{domain.TransferDraft, domain.TransferApproved}).
		Update("status", domain.TransferCancelled).Error
}

func (s *Service) List(tenantID uuid.UUID) ([]domain.StockTransfer, error) {
	var items []domain.StockTransfer
	err := s.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&items).Error
	return items, err
}

func (s *Service) Get(tenantID, id uuid.UUID) (*domain.StockTransfer, error) {
	var t domain.StockTransfer
	if err := s.DB.Preload("Items").Where("tenant_id = ? AND id = ?", tenantID, id).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}