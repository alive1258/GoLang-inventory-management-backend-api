// Purchase order service — partial receiving supported.
// Lifecycle: DRAFT → SUBMITTED → APPROVED → PARTIALLY_RECEIVED → RECEIVED / CANCELLED.

package purchases

import (
	"errors"
	"time"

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

func (s *Service) Create(tenantID uuid.UUID, po *domain.PurchaseOrder, userID uuid.UUID) error {
	po.TenantID = tenantID
	po.Status = domain.PurchaseDraft
	po.CreatedBy = &userID
	total := decimal.Zero
	for i := range po.Items {
		total = total.Add(po.Items[i].Quantity.Mul(po.Items[i].UnitPrice))
		po.Items[i].ReceivedQuantity = decimal.Zero
	}
	po.TotalAmount = total
	return s.DB.Create(po).Error
}

func (s *Service) Submit(tenantID, id uuid.UUID) error {
	return s.DB.Model(&domain.PurchaseOrder{}).
		Where("tenant_id = ? AND id = ? AND status = ?", tenantID, id, domain.PurchaseDraft).
		Update("status", domain.PurchaseSubmitted).Error
}

func (s *Service) Approve(tenantID, id uuid.UUID) error {
	return s.DB.Model(&domain.PurchaseOrder{}).
		Where("tenant_id = ? AND id = ? AND status = ?", tenantID, id, domain.PurchaseSubmitted).
		Update("status", domain.PurchaseApproved).Error
}

func (s *Service) Receive(tenantID, id, userID uuid.UUID, receipt domain.GoodsReceipt) error {
	var po domain.PurchaseOrder
	if err := s.DB.Preload("Items").Where("tenant_id = ? AND id = ?", tenantID, id).First(&po).Error; err != nil {
		return err
	}
	if po.Status != domain.PurchaseApproved && po.Status != domain.PurchasePartiallyReceived {
		return errors.New("purchase order must be approved before receiving")
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		receipt.TenantID = tenantID
		receipt.PurchaseOrderID = po.ID
		receipt.ReceivedBy = &userID
		receipt.ReceivedAt = time.Now()
		if err := tx.Create(&receipt).Error; err != nil {
			return err
		}
		allReceived := true
		for i := range receipt.Items {
			ri := receipt.Items[i]
			ri.GoodsReceiptID = receipt.ID
			if err := tx.Create(&ri).Error; err != nil {
				return err
			}
			// Find matching PO item and increment received quantity.
			for j := range po.Items {
				if po.Items[j].ProductID == ri.ProductID {
					newReceived := po.Items[j].ReceivedQuantity.Add(ri.Quantity)
					po.Items[j].ReceivedQuantity = newReceived
					if err := tx.Model(&domain.PurchaseOrderItem{}).
						Where("id = ?", po.Items[j].ID).
						Update("received_quantity", newReceived).Error; err != nil {
						return err
					}
					if newReceived.LessThan(po.Items[j].Quantity) {
						allReceived = false
					}
					break
				}
			}
			// Add stock and create ledger entry.
			input := stock.StockInput{
				TenantID:      tenantID,
				ProductID:     ri.ProductID,
				WarehouseID:   po.WarehouseID,
				Quantity:      ri.Quantity,
				ReferenceType: "PURCHASE_ORDER",
				ReferenceID:   &po.ID,
				CreatedBy:     userID,
				Notes:         "Goods receipt " + receipt.ID.String(),
			}
			if err := s.StockService.StockIn(input); err != nil {
				return err
			}
		}
		newStatus := domain.PurchasePartiallyReceived
		if allReceived {
			newStatus = domain.PurchaseReceived
		}
		return tx.Model(&domain.PurchaseOrder{}).
			Where("id = ?", po.ID).
			Update("status", newStatus).Error
	})
}

func (s *Service) Cancel(tenantID, id uuid.UUID) error {
	return s.DB.Model(&domain.PurchaseOrder{}).
		Where("tenant_id = ? AND id = ? AND status IN ?", tenantID, id,
			[]string{domain.PurchaseDraft, domain.PurchaseSubmitted, domain.PurchaseApproved}).
		Update("status", domain.PurchaseCancelled).Error
}

func (s *Service) List(tenantID uuid.UUID) ([]domain.PurchaseOrder, error) {
	var items []domain.PurchaseOrder
	err := s.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&items).Error
	return items, err
}

func (s *Service) Get(tenantID, id uuid.UUID) (*domain.PurchaseOrder, error) {
	var po domain.PurchaseOrder
	if err := s.DB.Preload("Items").Where("tenant_id = ? AND id = ?", tenantID, id).First(&po).Error; err != nil {
		return nil, err
	}
	return &po, nil
}