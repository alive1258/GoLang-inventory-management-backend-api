// Stock service — the heart of the inventory engine.
// Every stock mutation goes through a ledger transaction.
// Uses atomic conditional updates to prevent negative stock.

package stock

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/yourusername/inventory-management-api/internal/domain"
)

type Service struct {
	DB *gorm.DB
}

func NewService(db *gorm.DB) *Service { return &Service{DB: db} }

type StockInput struct {
	TenantID    uuid.UUID
	ProductID   uuid.UUID
	WarehouseID uuid.UUID
	Quantity    decimal.Decimal
	Notes       string
	CreatedBy   uuid.UUID
	ReferenceType string
	ReferenceID *uuid.UUID
}

// StockIn adds stock and records a PURCHASE_IN ledger entry.
func (s *Service) StockIn(input StockInput) error {
	if input.Quantity.LessThanOrEqual(decimal.Zero) {
		return errors.New("quantity must be greater than zero")
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		// Verify product & warehouse exist and belong to tenant.
		var count int64
		if err := tx.Model(&domain.Product{}).
			Where("id = ? AND tenant_id = ? AND is_active = true", input.ProductID, input.TenantID).
			Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return errors.New("product not found or inactive")
		}
		if err := tx.Model(&domain.Warehouse{}).
			Where("id = ? AND tenant_id = ? AND is_active = true", input.WarehouseID, input.TenantID).
			Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return errors.New("warehouse not found or inactive")
		}

		// Atomic upsert-ish: try update first, create if missing.
		res := tx.Model(&domain.InventoryStock{}).
			Where("tenant_id = ? AND product_id = ? AND warehouse_id = ?",
				input.TenantID, input.ProductID, input.WarehouseID).
			UpdateColumn("quantity", gorm.Expr("quantity + ?", input.Quantity))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			stock := domain.InventoryStock{
				TenantID:    input.TenantID,
				ProductID:   input.ProductID,
				WarehouseID: input.WarehouseID,
				Quantity:    input.Quantity,
			}
			if err := tx.Create(&stock).Error; err != nil {
				return fmt.Errorf("create stock: %w", err)
			}
		}

		txType := domain.TxPurchaseIn
		if input.ReferenceType == "ADJUSTMENT" {
			txType = domain.TxAdjustmentIn
		}

		txEntry := domain.InventoryTransaction{
			TenantID:        input.TenantID,
			ProductID:       input.ProductID,
			WarehouseID:     input.WarehouseID,
			TransactionType: txType,
			Quantity:        input.Quantity,
			ReferenceType:   input.ReferenceType,
			ReferenceID:     input.ReferenceID,
			Notes:           input.Notes,
			CreatedBy:       &input.CreatedBy,
		}
		return tx.Create(&txEntry).Error
	})
}

// StockOut deducts stock atomically. Never allows negative available stock.
func (s *Service) StockOut(input StockInput) error {
	if input.Quantity.LessThanOrEqual(decimal.Zero) {
		return errors.New("quantity must be greater than zero")
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&domain.InventoryStock{}).
			Where(`
				tenant_id = ?
				AND product_id = ?
				AND warehouse_id = ?
				AND quantity - reserved_quantity >= ?
			`,
				input.TenantID,
				input.ProductID,
				input.WarehouseID,
				input.Quantity,
			).
			UpdateColumn("quantity", gorm.Expr("quantity - ?", input.Quantity))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return errors.New("insufficient available stock")
		}

		txType := domain.TxSaleOut
		if input.ReferenceType == "TRANSFER" {
			txType = domain.TxTransferOut
		} else if input.ReferenceType == "ADJUSTMENT" {
			txType = domain.TxAdjustmentOut
		}

		txEntry := domain.InventoryTransaction{
			TenantID:        input.TenantID,
			ProductID:       input.ProductID,
			WarehouseID:     input.WarehouseID,
			TransactionType: txType,
			Quantity:        input.Quantity,
			ReferenceType:   input.ReferenceType,
			ReferenceID:     input.ReferenceID,
			Notes:           input.Notes,
			CreatedBy:       &input.CreatedBy,
		}
		return tx.Create(&txEntry).Error
	})
}

// TransferIn is used internally by the transfer module to credit the destination warehouse.
func (s *Service) TransferIn(input StockInput) error {
	if input.Quantity.LessThanOrEqual(decimal.Zero) {
		return errors.New("quantity must be greater than zero")
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&domain.InventoryStock{}).
			Where("tenant_id = ? AND product_id = ? AND warehouse_id = ?",
				input.TenantID, input.ProductID, input.WarehouseID).
			UpdateColumn("quantity", gorm.Expr("quantity + ?", input.Quantity))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			stock := domain.InventoryStock{
				TenantID:    input.TenantID,
				ProductID:   input.ProductID,
				WarehouseID: input.WarehouseID,
				Quantity:    input.Quantity,
			}
			if err := tx.Create(&stock).Error; err != nil {
				return err
			}
		}
		txEntry := domain.InventoryTransaction{
			TenantID:        input.TenantID,
			ProductID:       input.ProductID,
			WarehouseID:     input.WarehouseID,
			TransactionType: domain.TxTransferIn,
			Quantity:        input.Quantity,
			ReferenceType:   input.ReferenceType,
			ReferenceID:     input.ReferenceID,
			Notes:           input.Notes,
			CreatedBy:       &input.CreatedBy,
		}
		return tx.Create(&txEntry).Error
	})
}