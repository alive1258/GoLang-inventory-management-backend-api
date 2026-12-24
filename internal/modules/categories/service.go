// Category business logic.

package categories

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

func (s *Service) Create(tenantID uuid.UUID, req CreateCategoryRequest) (*domain.Category, error) {
	c := &domain.Category{
		TenantID: tenantID,
		Name:     req.Name,
		ParentID: req.ParentID,
	}
	if err := s.Repo.Create(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) List(tenantID uuid.UUID) ([]domain.Category, error) {
	return s.Repo.List(tenantID)
}

func (s *Service) Get(tenantID, id uuid.UUID) (*domain.Category, error) {
	return s.Repo.Get(tenantID, id)
}

func (s *Service) Update(tenantID, id uuid.UUID, req UpdateCategoryRequest) error {
	updates := map[string]interface{}{}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.ParentID != nil {
		updates["parent_id"] = *req.ParentID
	}
	if len(updates) == 0 {
		return errors.New("no fields to update")
	}
	return s.Repo.Update(tenantID, id, updates)
}

func (s *Service) Delete(tenantID, id uuid.UUID) error {
	has, err := s.Repo.HasProducts(tenantID, id)
	if err != nil {
		return err
	}
	if has {
		return errors.New("cannot delete category with products")
	}
	return s.Repo.Delete(tenantID, id)
}