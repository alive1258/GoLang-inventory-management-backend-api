// Supplier business logic.

package suppliers

import (
	"errors"

	"github.com/google/uuid"

	"github.com/yourusername/inventory-management-api/internal/domain"
)

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{Repo: repo}
}

func (s *Service) Create(tenantID uuid.UUID, req CreateSupplierRequest) (*domain.Supplier, error) {
	sup := &domain.Supplier{
		TenantID:     tenantID,
		Name:         req.Name,
		Email:        req.Email,
		Phone:        req.Phone,
		Address:      req.Address,
		PaymentTerms: req.PaymentTerms,
		IsActive:     true,
	}
	if err := s.Repo.Create(sup); err != nil {
		return nil, err
	}
	return sup, nil
}

func (s *Service) List(tenantID uuid.UUID) ([]domain.Supplier, error) {
	return s.Repo.List(tenantID)
}

func (s *Service) Get(tenantID, id uuid.UUID) (*domain.Supplier, error) {
	return s.Repo.Get(tenantID, id)
}

func (s *Service) Update(tenantID, id uuid.UUID, req UpdateSupplierRequest) error {
	updates := map[string]interface{}{}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Email != nil {
		updates["email"] = *req.Email
	}
	if req.Phone != nil {
		updates["phone"] = *req.Phone
	}
	if req.Address != nil {
		updates["address"] = *req.Address
	}
	if req.PaymentTerms != nil {
		updates["payment_terms"] = *req.PaymentTerms
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if len(updates) == 0 {
		return errors.New("no fields to update")
	}
	return s.Repo.Update(tenantID, id, updates)
}

func (s *Service) Archive(tenantID, id uuid.UUID) error {
	return s.Repo.Archive(tenantID, id)
}

func (s *Service) Purchases(tenantID, supplierID uuid.UUID) ([]domain.PurchaseOrder, error) {
	return s.Repo.Purchases(tenantID, supplierID)
}