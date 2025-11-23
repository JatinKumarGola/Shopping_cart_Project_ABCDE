package database

import (
	"backend/models"

	"github.com/jinzhu/gorm"
	_ "github.com/glebarez/sqlite"
)

var DB *gorm.DB

// InitDB initializes the database connection
func InitDB() (*gorm.DB, error) {
	var err error
	DB, err = gorm.Open("sqlite", "shopping_cart.db")
	if err != nil {
		return nil, err
	}

	// Auto migrate the schema
	DB.AutoMigrate(&models.User{})
	DB.AutoMigrate(&models.Item{})
	DB.AutoMigrate(&models.Cart{})
	DB.AutoMigrate(&models.CartItem{})
	DB.AutoMigrate(&models.Order{})
	DB.AutoMigrate(&models.OrderItem{})

	return DB, nil
}

// GetDB returns the database instance
func GetDB() *gorm.DB {
	return DB
}



