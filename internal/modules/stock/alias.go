// Bridge file: exposes a local alias for the InventoryStock domain type
// so handler.go stays readable without importing domain directly.

package stock

import "github.com/yourusername/inventory-management-api/internal/domain"

type domainInventoryStock = domain.InventoryStock