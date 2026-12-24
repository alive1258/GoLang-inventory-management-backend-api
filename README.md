# Inventory Management API – Go, Echo & PostgreSQL

A production-oriented Inventory Management REST API built with **Golang, Echo Framework, PostgreSQL, and GORM**.

The project follows a modular monolith architecture with a clean separation of concerns across handlers, services, repositories, domain models, and database layers.

## Project Structure & File-by-File Explanation

### `cmd/api/`

- `main.go` – Application entry point; initializes the database, middleware, routes, and HTTP server.

### `config/`

- `config.go` – Loads and manages application environment variables and configuration.

### `internal/database/`

- `postgres.go` – Establishes PostgreSQL database connections and configures connection pooling.
- `migrations/` – Contains database schema migrations and version management.

### `internal/domain/`

- `product.go` – Product entity, SKU, barcode, pricing, and product attributes.
- `supplier.go` – Supplier entity and contact information.
- `warehouse.go` – Warehouse and storage location entities.
- `inventory.go` – Stock balance and inventory transaction entities.
- `purchase.go` – Purchase order and goods receipt entities.
- `transfer.go` – Warehouse stock transfer entities.
- `sales.go` – Sales order and sales item entities.

### `internal/modules/`

Each module follows a consistent structure:

- `handler.go` – Handles HTTP requests and responses.
- `service.go` – Implements business logic and validation.
- `repository.go` – Handles database operations.
- `dto.go` – Defines request and response data structures.
- `routes.go` – Registers module-specific API endpoints.

Modules include:

- `auth/` – Authentication, JWT, refresh tokens, and session management.
- `users/` – User management and account operations.
- `roles/` – Role-based access control and permissions.
- `products/` – Product and SKU management.
- `categories/` – Product category management.
- `suppliers/` – Supplier management and purchase history.
- `warehouses/` – Warehouse and storage location management.
- `inventory/` – Inventory balance and stock tracking.
- `stock/` – Stock IN, OUT, adjustments, reservations, and movement history.
- `transfers/` – Inter-warehouse stock transfers.
- `purchases/` – Purchase orders, approvals, and goods receiving.
- `sales/` – Sales orders, fulfillment, and returns.
- `reports/` – Inventory valuation, stock movement, and business reports.
- `audit/` – User activity and inventory change tracking.

### `internal/middleware/`

- `auth.go` – JWT authentication middleware.
- `rbac.go` – Role and permission authorization.
- `logger.go` – Structured HTTP request logging.
- `recovery.go` – Panic recovery and error handling.

### `internal/pkg/`

- `response/` – Standardized API response structures.
- `validator/` – Request validation utilities.
- `errors/` – Centralized application errors.
- `pagination/` – Reusable pagination functionality.

### `internal/routes/`

- `routes.go` – Central API route registration and versioning.

### `migrations/`

- Contains version-controlled SQL migrations for tables, indexes, constraints, and relationships.

### `docs/`

- `openapi.yaml` – OpenAPI/Swagger API documentation.

### `tests/`

- `integration/` – Database and API integration tests.
- `fixtures/` – Reusable test data and database fixtures.

### Root Configuration Files

- `.env.example` – Example environment configuration.
- `Dockerfile` – Builds the application container.
- `docker-compose.yml` – Runs the API and PostgreSQL services.
- `Makefile` – Common development, migration, and testing commands.
- `go.mod` – Go module dependencies and project metadata.
- `README.md` – Project documentation, setup instructions, architecture, and API usage.

## Core Features

- Product, category, and SKU management.
- Supplier and warehouse management.
- Multi-warehouse inventory tracking.
- Stock IN and OUT operations.
- Stock reservations and adjustments.
- Inter-warehouse stock transfers.
- Purchase orders and goods receiving.
- Sales orders and inventory deduction.
- Low-stock alerts.
- Inventory transaction ledger.
- JWT authentication and RBAC.
- Audit logging and reporting.

## Engineering Principles

- Modular monolith architecture.
- Separation of concerns.
- Repository and service patterns.
- PostgreSQL transactions for inventory operations.
- Atomic stock updates and concurrency control.
- Database constraints and data integrity.
- Decimal-based financial calculations.
- API versioning and standardized responses.
- Automated testing and containerized deployment.

## Technology Stack

**Backend:** Go, Echo Framework  
**Database:** PostgreSQL  
**ORM:** GORM  
**Authentication:** JWT  
**Validation:** go-playground/validator  
**Logging:** Zerolog  
**Documentation:** Swagger / OpenAPI  
**DevOps:** Docker, Docker Compose, GitHub Actions

---

**Architecture Goal:** Build a maintainable, scalable, and reliable inventory management backend capable of supporting real-world business operations across multiple warehouses.
