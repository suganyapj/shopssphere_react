package controllers

import (
	"net/http"
	"strconv"
"errors"
"gorm.io/gorm"
	"shopsphere_backend/services"

	"github.com/gin-gonic/gin"
)

func getAuthenticatedUserID(c *gin.Context) (uint, bool) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}

	userIDFloat, ok := userIDValue.(float64)
	if !ok || userIDFloat <= 0 {
		return 0, false
	}

	return uint(userIDFloat), true
}

// Add product to cart
func AddToCart(c *gin.Context) {
	userID, ok := getAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user information"})
		return
	}

	var request struct {
		ProductID uint `json:"product_id" binding:"required"`
		Quantity  int  `json:"quantity" binding:"required,gt=0"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid cart data"})
		return
	}

	if err := services.AddToCart(userID, request.ProductID, request.Quantity); err != nil {
		status := http.StatusInternalServerError

		if err.Error() == "product not found" ||
			err.Error() == "quantity must be greater than zero" {
			status = http.StatusBadRequest
		}

		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Product added to cart successfully",
	})
}

// Get customer's cart
func GetCart(c *gin.Context) {
	userID, ok := getAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user information"})
		return
	}

	cartItems, err := services.GetCart(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch cart"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"cart": cartItems})
}

// Update cart quantity
func UpdateCartItem(c *gin.Context) {
	userID, ok := getAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user information"})
		return
	}

	itemID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || itemID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid cart item ID"})
		return
	}

	var request struct {
		Quantity int `json:"quantity" binding:"required,gt=0"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid quantity"})
		return
	}

	if err := services.UpdateCartQuantity(userID, uint(itemID), request.Quantity); err != nil {

    if errors.Is(err, gorm.ErrRecordNotFound) {
        c.JSON(http.StatusNotFound, gin.H{"error": "Cart item not found"})
        return
    }

     if errors.Is(err, errors.New("quantity must be greater than zero")) {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid quantity"})
        return
     }

    c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update cart"})
    return
}

	 c.JSON(http.StatusOK, gin.H{"message": "Cart updated successfully"})
}

// Remove item from cart
func RemoveCartItem(c *gin.Context) {
	userID, ok := getAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user information"})
		return
	}

	itemID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || itemID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid cart item ID"})
		return
	}

	if err := services.RemoveCartItem(userID, uint(itemID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove cart item"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cart item removed successfully"})
}

// Clear customer's cart
func ClearCart(c *gin.Context) {
	userID, ok := getAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user information"})
		return
	}

	if err := services.ClearCart(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear cart"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cart cleared successfully"})
}
