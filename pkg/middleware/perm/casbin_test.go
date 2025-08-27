package perm

import (
	"fmt"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestCasbin(t *testing.T) {
	// Open a database connection.
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	c, err := NewCasbin(WithCasbinGormAdapter(db))
	if err != nil {
		panic(err)
	}

	// Add a new permission rule.
	if err := c.AddPermission("alice", "data1", "read"); err != nil {
		// Handle error.
	}

	// Remove a permission rule.
	if err := c.DeletePermission("bob", "data2", "write"); err != nil {
		// Handle error.
	}

	// Add a new role inheritance rule.
	if err := c.AddRoleInheritance("admin", "user"); err != nil {
		// Handle error.
	}

	// Delete a role inheritance rule.
	if err := c.DeleteRoleInheritance("admin", "user"); err != nil {
		// Handle error.
	}

	// Check if a permission rule exists.
	if c.HasPermission("alice", "data1", "read") {
		fmt.Println("Alice has read access to data1.")
	}

	if !c.HasPermission("alice", "data2", "read") {
		fmt.Println("Alice don't read access to data1.")
	}
}
