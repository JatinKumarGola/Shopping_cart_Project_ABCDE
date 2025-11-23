package main

import (
	"log"

	"backend/database"
	"backend/handlers"
	"backend/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize database
	if _, err := database.InitDB(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.DB.Close()

	// Setup router
	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Public routes
	{
		// User routes
		r.POST("/users", handlers.CreateUser)
		r.GET("/users", handlers.ListUsers)
		r.POST("/users/login", handlers.Login)

		// Item routes
		r.POST("/items", handlers.CreateItem)
		r.GET("/items", handlers.ListItems)
	}

	// Protected routes (require authentication)
	protected := r.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		// Cart routes
		protected.POST("/carts", handlers.CreateCart)
		protected.GET("/carts", handlers.ListCarts)
		protected.GET("/carts/user", handlers.GetUserCart)

		// Order routes
		protected.POST("/orders", handlers.CreateOrder)
		protected.GET("/orders", handlers.ListOrders)
		protected.GET("/orders/user", handlers.GetUserOrders)
	}

	// Start server
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

