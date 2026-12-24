// Seed default roles and permissions.
// Ensures core roles exist for each tenant when the platform starts.

package seed

import (
	"gorm.io/gorm"

	"github.com/yourusername/inventory-management-api/internal/domain"
)

var defaultRoles = []string{
	"Super Admin",
	"Admin",
	"Inventory Manager",
	"Warehouse Manager",
	"Purchase Manager",
	"Sales Manager",
	"Accountant",
	"Staff",
	"Viewer",
}

func Run(db *gorm.DB) error {
	// Seed global permissions.
	perms := []domain.Permission{
		{Name: "product:read", Resource: "product", Action: "read"},
		{Name: "product:write", Resource: "product", Action: "write"},
		{Name: "stock:read", Resource: "stock", Action: "read"},
		{Name: "stock:write", Resource: "stock", Action: "write"},
		{Name: "transfer:read", Resource: "transfer", Action: "read"},
		{Name: "transfer:write", Resource: "transfer", Action: "write"},
		{Name: "purchase:read", Resource: "purchase", Action: "read"},
		{Name: "purchase:write", Resource: "purchase", Action: "write"},
		{Name: "sales:read", Resource: "sales", Action: "read"},
		{Name: "sales:write", Resource: "sales", Action: "write"},
		{Name: "report:read", Resource: "report", Action: "read"},
	}
	for _, p := range perms {
		var existing domain.Permission
		if err := db.Where("name = ?", p.Name).First(&existing).Error; err == gorm.ErrRecordNotFound {
			db.Create(&p)
		}
	}
	return nil
}