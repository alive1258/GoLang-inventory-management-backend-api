// Master route registration — wires every module (including the new ones).

package routes

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"github.com/yourusername/inventory-management-api/config"
	"github.com/yourusername/inventory-management-api/internal/middleware"
	"github.com/yourusername/inventory-management-api/internal/modules/audit"
	"github.com/yourusername/inventory-management-api/internal/modules/auth"
	"github.com/yourusername/inventory-management-api/internal/modules/categories"
	"github.com/yourusername/inventory-management-api/internal/modules/inventory"
	"github.com/yourusername/inventory-management-api/internal/modules/products"
	"github.com/yourusername/inventory-management-api/internal/modules/purchases"
	"github.com/yourusername/inventory-management-api/internal/modules/reports"
	"github.com/yourusername/inventory-management-api/internal/modules/sales"
	"github.com/yourusername/inventory-management-api/internal/modules/stock"
	"github.com/yourusername/inventory-management-api/internal/modules/suppliers"
	"github.com/yourusername/inventory-management-api/internal/modules/transfers"
	"github.com/yourusername/inventory-management-api/internal/modules/warehouses"
	"github.com/yourusername/inventory-management-api/internal/pkg/validator"
)

func Register(e *echo.Echo, db *gorm.DB, cfg *config.Config) {
	e.Validator = validator.New()
	api := e.Group("/api/v1")

	authMw := middleware.Auth(cfg.JWTSecret)

	// Auth (public + protected routes).
	authRepo := auth.NewRepository(db)
	authSvc := auth.NewService(authRepo, cfg)
	authH := auth.NewHandler(authSvc)
	auth.RegisterRoutes(api, authH, authMw)

	protected := api.Group("", authMw)

	// Stock engine (shared with transfers/purchases/sales).
	stockSvc := stock.NewService(db)
	stockH := stock.NewHandler(stockSvc)
	stock.RegisterRoutes(protected, stockH)

	// Inventory read/reservations.
	invSvc := inventory.NewService(inventory.NewRepository(db))
	invH := inventory.NewHandler(invSvc)
	inventory.RegisterRoutes(protected, invH)

	// Products.
	prodSvc := products.NewService(products.NewRepository(db))
	prodH := products.NewHandler(prodSvc)
	products.RegisterRoutes(protected, prodH)

	// Categories.
	catSvc := categories.NewService(categories.NewRepository(db))
	catH := categories.NewHandler(catSvc)
	categories.RegisterRoutes(protected, catH)

	// Warehouses.
	whSvc := warehouses.NewService(warehouses.NewRepository(db))
	whH := warehouses.NewHandler(whSvc)
	warehouses.RegisterRoutes(protected, whH)

	// Suppliers.
	supSvc := suppliers.NewService(suppliers.NewRepository(db))
	supH := suppliers.NewHandler(supSvc)
	suppliers.RegisterRoutes(protected, supH)

	// Transfers.
	trSvc := transfers.NewService(transfers.NewRepository(db), db, stockSvc)
	trH := transfers.NewHandler(trSvc)
	transfers.RegisterRoutes(protected, trH)

	// Purchases.
	poSvc := purchases.NewService(purchases.NewRepository(db), db, stockSvc)
	poH := purchases.NewHandler(poSvc)
	purchases.RegisterRoutes(protected, poH)

	// Sales.
	soSvc := sales.NewService(sales.NewRepository(db), db, stockSvc)
	soH := sales.NewHandler(soSvc)
	sales.RegisterRoutes(protected, soH)

	// Reports.
	rptSvc := reports.NewService(reports.NewRepository(db))
	rptH := reports.NewHandler(rptSvc)
	reports.RegisterRoutes(protected, rptH)

	// Audit.
	audSvc := audit.NewService(audit.NewRepository(db))
	audH := audit.NewHandler(audSvc)
	audit.RegisterRoutes(protected, audH)

	// Health check.
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})
}