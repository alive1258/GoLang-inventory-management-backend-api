// Inventory read/reservation service.

package inventory

import (
	"errors"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/yourusername/inventory-management-api/internal/domain"
)

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{Repo: repo}
}

func (s *Service) ListBalances(tenantID uuid.UUID, page, limit int) ([]StockBalanceDTO, int64, error) {
	items, total, err := s.Repo.ListBalances(tenantID, page, limit)
	if err != nil {
		return nil, 0, err
	}
	out := make([]StockBalanceDTO, 0, len(items))
	for _, it := range items {
		out = append(out, StockBalanceDTO{
			ID:               it.ID,
			ProductID:        it.ProductID,
			WarehouseID:      it.WarehouseID,
			Quantity:         it.Quantity,
			ReservedQuantity: it.ReservedQuantity,
			Available:        it.Quantity.Sub(it.ReservedQuantity),
		})
	}
	return out, total, nil
}

func (s *Service) ListTransactions(tenantID uuid.UUID, page, limit int) ([]domain.InventoryTransaction, int64, error) {
	return s.Repo.ListTransactions(tenantID, page, limit)
}

func (s *Service) LowStock(tenantID uuid.UUID) ([]domain.InventoryStock, error) {
	return s.Repo.LowStock(tenantID)
}

func (s *Service) Reserve(tenantID uuid.UUID, req ReservationRequest) error {
	if req.Quantity.LessThanOrEqual(decimal.Zero) {
		return errors.New("quantity must be greater than zero")
	}
	return s.Repo.Reserve(tenantID, req.ProductID, req.WarehouseID, req.Quantity)
}

func (s *Service) Release(tenantID uuid.UUID, req ReservationRequest) error {
	if req.Quantity.LessThanOrEqual(decimal.Zero) {
		return errors.New("quantity must be greater than zero")
	}
	return s.Repo.Release(tenantID, req.ProductID, req.WarehouseID, req.Quantity)
}