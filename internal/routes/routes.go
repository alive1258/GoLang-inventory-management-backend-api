// Master route registration.
// Wires all modules, attaches JWT auth and RBAC where required.

package routes

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"github.com/yourusername/inventory-management-api/config"
	"github.com/yourusername/inventory-management-api/internal/middleware"
	"github.com/yourusername/inventory-management-api/internal/modules/auth"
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

	// Auth module (public + protected routes).
	authRepo := auth.NewRepository(db)
	authSvc := auth.NewService(authRepo, cfg)
	authH := auth.NewHandler(authSvc)
	auth.RegisterRoutes(api, authH, authMw)

	// Protected group.
	protected := api.Group("", authMw)

	// Stock engine.
	stockSvc := stock.NewService(db)
	stockH := stock.NewHandler(stockSvc)
	stock.RegisterRoutes(protected, stockH)

	// Products.
	prodSvc := products.NewService(db)
	prodH := products.NewHandler(prodSvc)
	products.RegisterRoutes(protected, prodH)

	// Warehouses.
	whSvc := warehouses.NewService(db)
	whH := warehouses.NewHandler(whSvc)
	warehouses.RegisterRoutes(protected, whH)

	// Suppliers.
	supSvc := suppliers.NewService(db)
	supH := suppliers.NewHandler(supSvc)
	suppliers.RegisterRoutes(protected, supH)

	// Transfers.
	trSvc := transfers.NewService(db, stockSvc)
	trH := transfers.NewHandler(trSvc)
	transfers.RegisterRoutes(protected, trH)

	// Purchases.
	poSvc := purchases.NewService(db, stockSvc)
	poH := purchases.NewHandler(poSvc)
	purchases.RegisterRoutes(protected, poH)

	// Sales.
	soSvc := sales.NewService(db, stockSvc)
	soH := sales.NewHandler(soSvc)
	sales.RegisterRoutes(protected, soH)

	// Reports.
	rptSvc := reports.NewService(db)
	rptH := reports.NewHandler(rptSvc)
	reports.RegisterRoutes(protected, rptH)

	// Health check.
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})
}