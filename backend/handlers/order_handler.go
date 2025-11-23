package handlers

import (
	"net/http"

	"backend/database"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// CreateOrder handles order creation from cart
func CreateOrder(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req models.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get cart and verify it belongs to the user
	var cart models.Cart
	if err := database.DB.Preload("CartItems.Item").Where("id = ? AND user_id = ?", req.CartID, userID).First(&cart).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cart not found or doesn't belong to user"})
		return
	}

	if len(cart.CartItems) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cart is empty"})
		return
	}

	// Create order
	order := models.Order{
		UserID: userID.(uint),
	}
	if err := database.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	// Add cart items to order
	for _, cartItem := range cart.CartItems {
		orderItem := models.OrderItem{
			OrderID: order.ID,
			ItemID:  cartItem.ItemID,
		}
		if err := database.DB.Create(&orderItem).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order item"})
			return
		}
	}

	// Clear cart after order is created
	database.DB.Where("cart_id = ?", cart.ID).Delete(&models.CartItem{})

	// Load order with items
	database.DB.Preload("OrderItems.Item").First(&order, order.ID)

	c.JSON(http.StatusCreated, order)
}

// ListOrders handles listing all orders
func ListOrders(c *gin.Context) {
	var orders []models.Order
	if err := database.DB.Preload("OrderItems.Item").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch orders"})
		return
	}

	c.JSON(http.StatusOK, orders)
}

// GetUserOrders handles getting orders for the current user
func GetUserOrders(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var orders []models.Order
	if err := database.DB.Preload("OrderItems.Item").Where("user_id = ?", userID).Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch orders"})
		return
	}

	c.JSON(http.StatusOK, orders)
}



