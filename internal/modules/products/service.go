// Product business logic.

package products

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

func (s *Service) Create(tenantID uuid.UUID, req CreateProductRequest) (*domain.Product, error) {
	exists, err := s.Repo.SKUExists(tenantID, req.SKU)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("SKU already exists for this tenant")
	}
	p := &domain.Product{
		TenantID:     tenantID,
		SKU:          req.SKU,
		Barcode:      req.Barcode,
		Name:         req.Name,
		Description:  req.Description,
		CategoryID:   req.CategoryID,
		UnitID:       req.UnitID,
		CostPrice:    req.CostPrice,
		SellingPrice: req.SellingPrice,
		ReorderLevel: req.ReorderLevel,
		IsActive:     true,
	}
	if p.CostPrice.IsZero() {
		p.CostPrice = decimal.Zero
	}
	if p.SellingPrice.IsZero() {
		p.SellingPrice = decimal.Zero
	}
	if p.ReorderLevel.IsZero() {
		p.ReorderLevel = decimal.Zero
	}
	if err := s.Repo.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) List(tenantID uuid.UUID, page, limit int) ([]domain.Product, int64, error) {
	return s.Repo.List(tenantID, page, limit)
}

func (s *Service) Get(tenantID, id uuid.UUID) (*domain.Product, error) {
	return s.Repo.Get(tenantID, id)
}

func (s *Service) Update(tenantID, id uuid.UUID, req UpdateProductRequest) error {
	updates := map[string]interface{}{}
	if req.Barcode != nil {
		updates["barcode"] = *req.Barcode
	}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.CategoryID != nil {
		updates["category_id"] = *req.CategoryID
	}
	if req.UnitID != nil {
		updates["unit_id"] = *req.UnitID
	}
	if req.CostPrice != nil {
		updates["cost_price"] = *req.CostPrice
	}
	if req.SellingPrice != nil {
		updates["selling_price"] = *req.SellingPrice
	}
	if req.ReorderLevel != nil {
		updates["reorder_level"] = *req.ReorderLevel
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

func (s *Service) Stock(tenantID, productID uuid.UUID) ([]domain.InventoryStock, error) {
	return s.Repo.Stock(tenantID, productID)
}

func (s *Service) Transactions(tenantID, productID uuid.UUID, limit int) ([]domain.InventoryTransaction, error) {
	return s.Repo.Transactions(tenantID, productID, limit)
}