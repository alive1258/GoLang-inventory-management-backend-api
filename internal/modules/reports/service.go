// Reports business logic — thin wrapper over repository.

package reports

import (
	"github.com/google/uuid"

	"github.com/yourusername/inventory-management-api/internal/domain"
)

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{Repo: repo}
}

func (s *Service) LowStock(tenantID uuid.UUID) ([]LowStockRow, error) {
	return s.Repo.LowStock(tenantID)
}

func (s *Service) StockValuation(tenantID uuid.UUID) ([]ValuationRow, error) {
	return s.Repo.StockValuation(tenantID)
}

func (s *Service) StockMovement(tenantID uuid.UUID, days int) ([]MovementRow, error) {
	return s.Repo.StockMovement(tenantID, days)
}

func (s *Service) DashboardSummary(tenantID uuid.UUID) (*DashboardSummary, error) {
	return s.Repo.DashboardSummary(tenantID)
}

func (s *Service) TransactionHistory(tenantID uuid.UUID, limit int) ([]domain.InventoryTransaction, error) {
	return s.Repo.TransactionHistory(tenantID, limit)
}