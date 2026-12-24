// Go module definition and dependency list for the inventory management API.
// Run `go mod tidy` after adding/removing dependencies.

module github.com/yourusername/inventory-management-api

go 1.22

require (
	github.com/go-playground/validator/v10 v10.19.0
	github.com/golang-jwt/jwt/v5 v5.2.1
	github.com/google/uuid v1.6.0
	github.com/joho/godotenv v1.5.1
	github.com/labstack/echo/v4 v4.11.4
	github.com/rs/zerolog v1.32.0
	github.com/shopspring/decimal v1.3.1
	golang.org/x/crypto v0.21.0
	gorm.io/driver/postgres v1.5.7
	gorm.io/gorm v1.25.7
)