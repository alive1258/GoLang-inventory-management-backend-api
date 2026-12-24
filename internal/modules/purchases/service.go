// Purchase order business logic with partial receiving.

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
	Repo         *Repository
	DB           *gorm.DB
	StockService *stock.Service
}

func NewService(repo *Repository, db *gorm.DB, ss *stock.Service) *Service {
	return &Service{Repo: repo, DB: db, StockService: ss}
}

func (s *Service) Create(tenantID uuid.UUID, req CreatePurchaseRequest, userID uuid.UUID) (*domain.PurchaseOrder, error) {
	po := &domain.PurchaseOrder{
		TenantID:    tenantID,
		SupplierID:  req.SupplierID,
		WarehouseID: req.WarehouseID,
		Status:      domain.PurchaseDraft,
		Notes:       req.Notes,
		CreatedBy:   &userID,
	}
	total := decimal.Zero
	for _, it := range req.Items {
		total = total.Add(it.Quantity.Mul(it.UnitPrice))
		po.Items = append(po.Items, domain.PurchaseOrderItem{
			ProductID:        it.ProductID,
			Quantity:         it.Quantity,
			UnitPrice:        it.UnitPrice,
			ReceivedQuantity: decimal.Zero,
		})
	}
	po.TotalAmount = total
	if err := s.Repo.Create(po); err != nil {
		return nil, err
	}
	return po, nil
}

func (s *Service) List(tenantID uuid.UUID) ([]domain.PurchaseOrder, error) {
	return s.Repo.List(tenantID)
}

func (s *Service) Get(tenantID, id uuid.UUID) (*domain.PurchaseOrder, error) {
	return s.Repo.Get(tenantID, id)
}

func (s *Service) Submit(tenantID, id uuid.UUID) error {
	po, err := s.Repo.Get(tenantID, id)
	if err != nil {
		return err
	}
	if po.Status != domain.PurchaseDraft {
		return errors.New("only DRAFT purchase orders can be submitted")
	}
	rows, err := s.Repo.UpdateStatus(id, domain.PurchaseDraft, domain.PurchaseSubmitted)
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("purchase status changed concurrently")
	}
	return nil
}

func (s *Service) Approve(tenantID, id uuid.UUID) error {
	po, err := s.Repo.Get(tenantID, id)
	if err != nil {
		return err
	}
	if po.Status != domain.PurchaseSubmitted {
		return errors.New("only SUBMITTED purchase orders can be approved")
	}
	rows, err := s.Repo.UpdateStatus(id, domain.PurchaseSubmitted, domain.PurchaseApproved)
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("purchase status changed concurrently")
	}
	return nil
}

func (s *Service) Receive(tenantID, id, userID uuid.UUID, req ReceivePurchaseRequest) error {
	po, err := s.Repo.Get(tenantID, id)
	if err != nil {
		return err
	}
	if po.Status != domain.PurchaseApproved && po.Status != domain.PurchasePartiallyReceived {
		return errors.New("purchase order must be APPROVED before receiving")
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		receipt := domain.GoodsReceipt{
			TenantID:        tenantID,
			PurchaseOrderID: po.ID,
			ReceivedBy:      &userID,
			ReceivedAt:      time.Now(),
			Notes:           req.Notes,
		}
		if err := tx.Create(&receipt).Error; err != nil {
			return err
		}
		allReceived := true
		for _, reqItem := range req.Items {
			ri := domain.GoodsReceiptItem{
				GoodsReceiptID: receipt.ID,
				ProductID:      reqItem.ProductID,
				Quantity:       reqItem.Quantity,
				UnitCost:       reqItem.UnitCost,
			}
			if err := tx.Create(&ri).Error; err != nil {
				return err
			}
			matched := false
			for j := range po.Items {
				if po.Items[j].ProductID == reqItem.ProductID {
					matched = true
					newReceived := po.Items[j].ReceivedQuantity.Add(reqItem.Quantity)
					if newReceived.GreaterThan(po.Items[j].Quantity) {
						return errors.New("received quantity exceeds ordered quantity")
					}
					if err := tx.Model(&domain.PurchaseOrderItem{}).
						Where("id = ?", po.Items[j].ID).
						Update("received_quantity", newReceived).Error; err != nil {
						return err
					}
					po.Items[j].ReceivedQuantity = newReceived
					if newReceived.LessThan(po.Items[j].Quantity) {
						allReceived = false
					}
					break
				}
			}
			if !matched {
				return errors.New("product not found on purchase order")
			}
			input := stock.StockInput{
				TenantID:      tenantID,
				ProductID:     reqItem.ProductID,
				WarehouseID:   po.WarehouseID,
				Quantity:      reqItem.Quantity,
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
	po, err := s.Repo.Get(tenantID, id)
	if err != nil {
		return err
	}
	allowed := map[string]bool{
		domain.PurchaseDraft:     true,
		domain.PurchaseSubmitted: true,
		domain.PurchaseApproved:  true,
	}
	if !allowed[po.Status] {
		return errors.New("purchase order cannot be cancelled in its current status")
	}
	rows, err := s.Repo.UpdateStatus(id, po.Status, domain.PurchaseCancelled)
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("purchase status changed concurrently")
	}
	return nil
}