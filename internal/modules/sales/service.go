// Sales order business logic.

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
	Repo         *Repository
	DB           *gorm.DB
	StockService *stock.Service
}

func NewService(repo *Repository, db *gorm.DB, ss *stock.Service) *Service {
	return &Service{Repo: repo, DB: db, StockService: ss}
}

func (s *Service) Create(tenantID uuid.UUID, req CreateSalesRequest, userID uuid.UUID) (*domain.SalesOrder, error) {
	so := &domain.SalesOrder{
		TenantID:     tenantID,
		WarehouseID:  req.WarehouseID,
		CustomerName: req.CustomerName,
		Status:       domain.SalesDraft,
		CreatedBy:    &userID,
	}
	total := decimal.Zero
	for _, it := range req.Items {
		total = total.Add(it.Quantity.Mul(it.UnitPrice))
		so.Items = append(so.Items, domain.SalesOrderItem{
			ProductID: it.ProductID,
			Quantity:  it.Quantity,
			UnitPrice: it.UnitPrice,
		})
	}
	so.TotalAmount = total
	if err := s.Repo.Create(so); err != nil {
		return nil, err
	}
	return so, nil
}

func (s *Service) List(tenantID uuid.UUID) ([]domain.SalesOrder, error) {
	return s.Repo.List(tenantID)
}

func (s *Service) Get(tenantID, id uuid.UUID) (*domain.SalesOrder, error) {
	return s.Repo.Get(tenantID, id)
}

func (s *Service) Confirm(tenantID, id uuid.UUID) error {
	so, err := s.Repo.Get(tenantID, id)
	if err != nil {
		return err
	}
	if so.Status != domain.SalesDraft {
		return errors.New("only DRAFT sales orders can be confirmed")
	}
	rows, err := s.Repo.UpdateStatus(id, domain.SalesDraft, domain.SalesConfirmed)
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("sales status changed concurrently")
	}
	return nil
}

func (s *Service) Fulfill(tenantID, id, userID uuid.UUID) error {
	so, err := s.Repo.Get(tenantID, id)
	if err != nil {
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
		rows, err := s.Repo.UpdateStatus(so.ID, domain.SalesConfirmed, domain.SalesFulfilled)
		if err != nil {
			return err
		}
		if rows == 0 {
			return errors.New("sales status changed concurrently")
		}
		return nil
	})
}

func (s *Service) Cancel(tenantID, id uuid.UUID) error {
	so, err := s.Repo.Get(tenantID, id)
	if err != nil {
		return err
	}
	if so.Status != domain.SalesDraft && so.Status != domain.SalesConfirmed {
		return errors.New("only DRAFT or CONFIRMED sales orders can be cancelled")
	}
	rows, err := s.Repo.UpdateStatus(id, so.Status, domain.SalesCancelled)
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("sales status changed concurrently")
	}
	return nil
}