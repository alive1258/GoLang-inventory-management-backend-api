// Application entry point.
// Loads config, connects to PostgreSQL, runs migrations, seeds defaults,
// registers middleware and all module routes, then starts the Echo server.

package main

import (
	"log"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/yourusername/inventory-management-api/config"
	"github.com/yourusername/inventory-management-api/internal/database"
	"github.com/yourusername/inventory-management-api/internal/middleware"
	"github.com/yourusername/inventory-management-api/internal/routes"
	"github.com/yourusername/inventory-management-api/internal/seed"
)

func main() {
	// Load environment variables and configuration.
	cfg := config.Load()

	// Connect to PostgreSQL.
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	// Run GORM auto-migrations for all domain entities.
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	// Seed default roles, permissions and super admin.
	if err := seed.Run(db); err != nil {
		log.Fatalf("seed failed: %v", err)
	}

	// Create Echo instance.
	e := echo.New()
	e.HideBanner = true

	// Global middleware.
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(middleware.Secure())
	e.Use(middleware.Logger())
	e.Use(middleware.CORS())

	// Custom request logger using zerolog.
	e.Use(middleware.RequestLogger())

	// Register all API routes.
	routes.Register(e, db, cfg)

	// Start server.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("server listening on :%s", port)
	log.Fatal(e.Start(":" + port))
}