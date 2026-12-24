// Transfer business logic.

package transfers

import (
	"errors"

	"github.com/google/uuid"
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

func (s *Service) Create(tenantID uuid.UUID, req CreateTransferRequest, userID uuid.UUID) (*domain.StockTransfer, error) {
	if req.FromWarehouseID == req.ToWarehouseID {
		return nil, errors.New("source and destination warehouses must differ")
	}
	t := &domain.StockTransfer{
		TenantID:        tenantID,
		FromWarehouseID: req.FromWarehouseID,
		ToWarehouseID:   req.ToWarehouseID,
		Status:          domain.TransferDraft,
		Notes:           req.Notes,
		CreatedBy:       &userID,
	}
	for _, it := range req.Items {
		t.Items = append(t.Items, domain.StockTransferItem{
			ProductID: it.ProductID,
			Quantity:  it.Quantity,
		})
	}
	if err := s.Repo.Create(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) List(tenantID uuid.UUID) ([]domain.StockTransfer, error) {
	return s.Repo.List(tenantID)
}

func (s *Service) Get(tenantID, id uuid.UUID) (*domain.StockTransfer, error) {
	return s.Repo.Get(tenantID, id)
}

func (s *Service) Approve(tenantID, id uuid.UUID) error {
	t, err := s.Repo.Get(tenantID, id)
	if err != nil {
		return err
	}
	if t.Status != domain.TransferDraft {
		return errors.New("only DRAFT transfers can be approved")
	}
	rows, err := s.Repo.UpdateStatus(id, domain.TransferDraft, domain.TransferApproved)
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("transfer status changed concurrently")
	}
	return nil
}

func (s *Service) Dispatch(tenantID, id, userID uuid.UUID) error {
	t, err := s.Repo.Get(tenantID, id)
	if err != nil {
		return err
	}
	if t.Status != domain.TransferApproved {
		return errors.New("transfer must be APPROVED before dispatch")
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range t.Items {
			input := stock.StockInput{
				TenantID:      tenantID,
				ProductID:     item.ProductID,
				WarehouseID:   t.FromWarehouseID,
				Quantity:      item.Quantity,
				ReferenceType: "TRANSFER",
				ReferenceID:   &t.ID,
				CreatedBy:     userID,
			}
			if err := s.StockService.StockOut(input); err != nil {
				return err
			}
		}
		rows, err := s.Repo.UpdateStatus(t.ID, domain.TransferApproved, domain.TransferInTransit)
		if err != nil {
			return err
		}
		if rows == 0 {
			return errors.New("transfer status changed concurrently")
		}
		return nil
	})
}

func (s *Service) Receive(tenantID, id, userID uuid.UUID) error {
	t, err := s.Repo.Get(tenantID, id)
	if err != nil {
		return err
	}
	if t.Status != domain.TransferInTransit {
		return errors.New("transfer must be IN_TRANSIT before receiving")
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range t.Items {
			input := stock.StockInput{
				TenantID:      tenantID,
				ProductID:     item.ProductID,
				WarehouseID:   t.ToWarehouseID,
				Quantity:      item.Quantity,
				ReferenceType: "TRANSFER",
				ReferenceID:   &t.ID,
				CreatedBy:     userID,
			}
			if err := s.Stock