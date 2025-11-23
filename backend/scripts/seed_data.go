package main

import (
	"log"
	"backend/database"
	"backend/models"
)

func main() {
	// Initialize database
	if _, err := database.InitDB(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.DB.Close()

	// Create sample items
	items := []models.Item{
		{Name: "Laptop", Description: "High performance laptop with 16GB RAM", Price: 999.99},
		{Name: "Mouse", Description: "Wireless optical mouse", Price: 29.99},
		{Name: "Keyboard", Description: "Mechanical keyboard with RGB lighting", Price: 79.99},
		{Name: "Monitor", Description: "27-inch 4K monitor", Price: 399.99},
		{Name: "Headphones", Description: "Noise-cancelling wireless headphones", Price: 199.99},
	}

	for _, item := range items {
		if err := database.DB.Create(&item).Error; err != nil {
			log.Printf("Failed to create item %s: %v", item.Name, err)
		} else {
			log.Printf("Created item: %s", item.Name)
		}
	}

	log.Println("Seed data created successfully!")
}



