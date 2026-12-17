package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"shopsphere_backend/models"
	"shopsphere_backend/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Create a new order
func CreateOrder(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User authentication required",
		})
		return
	}

	userIDFloat, ok := userIDValue.(float64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid user information",
		})
		return
	}

	var request struct {
		Items []struct {
			ProductID uint `json:"product_id" binding:"required"`
			Quantity  int  `json:"quantity" binding:"required,gt=0"`
		} `json:"items" binding:"required,min=1"`

		Address       models.DeliveryAddress `json:"address" binding:"required"`
		PaymentMethod string                 `json:"payment_method"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid order data",
		})
		return
	}
	// Reject duplicate product IDs in an order.
seenProducts := make(map[uint]bool)

for _, item := range request.Items {
    if seenProducts[item.ProductID] {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Duplicate product IDs are not allowed",
        })
        return
    }

    seenProducts[item.ProductID] = true
}
	if request.PaymentMethod != "online" && request.PaymentMethod != "cod" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid payment method",
		})
		return
	}

	order := models.Order{
		UserID:        uint(userIDFloat),
		Status:        "pending",
		PaymentStatus: "unpaid",
		PaymentMethod: request.PaymentMethod,
		Address:       request.Address,
	}
	for _, item := range request.Items {
		order.Items = append(order.Items, models.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	if err := services.GetOrCreateOrder(&order); err != nil {

		if err.Error() == "insufficient stock" {
			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})
			return
		}

		if err.Error() == "product not found" ||
			err.Error() == "invalid product quantity" {

			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create order",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Order created successfully",
		"order":   order,
	})
}

// Get orders belonging to the logged-in user
func GetMyOrders(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User authentication required",
		})
		return
	}

	userIDFloat, ok := userIDValue.(float64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid user information",
		})
		return
	}

	orders, err := services.GetOrdersByUserID(uint(userIDFloat))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch orders",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"orders": orders,
	})
}

func GetOrderByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)

	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid order ID",
		})
		return
	}

	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	userIDFloat, ok := userIDValue.(float64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid user information",
		})
		return
	}

	order, err := services.GetOrderByID(uint(id))

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Order not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch order",
		})
		return
	}

	if order.UserID != uint(userIDFloat) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "You cannot access this order",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order": order,
	})
}

// Update order status
func UpdateOrderStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid order ID",
		})
		return
	}

	var request struct {
		Status string `json:"status" binding:"required,oneof=pending confirmed shipped delivered cancelled"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid order status",
		})
		return
	}

	if err := services.UpdateOrderStatus(uint(id), request.Status); err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Order not found",
			})
			return
		}

		if err.Error() == "pending order can only be confirmed or cancelled" ||
			err.Error() == "confirmed order can only be shipped or cancelled" ||
			err.Error() == "shipped order can only be delivered" ||
			err.Error() == "delivered order cannot be updated" ||
			err.Error() == "cancelled order cannot be updated" ||
			err.Error() == "invalid current order status"||
			  err.Error() == "paid orders require refund processing before cancellation" { 

			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update order status",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Order status updated successfully",
	})
}

// Get all orders for admin
func GetAllOrders(c *gin.Context) {
	orders, err := services.GetAllOrders()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch orders",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"orders": orders,
	})
}

func CancelMyOrder(c *gin.Context) {
	// 1. Get logged-in customer ID from JWT middleware.
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User authentication required",
		})
		return
	}

	userIDFloat, ok := userIDValue.(float64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid user information",
		})
		return
	}

	userID := uint(userIDFloat)

	// 2. Validate order ID from URL.
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid order ID",
		})
		return
	}

	// 3. Call service layer.
	err = services.CancelOrderByUserID(userID, uint(id))

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Order not found",
			})
			return
		}

		switch err.Error() {
		case "you cannot cancel this order":
			c.JSON(http.StatusForbidden, gin.H{
				"error": err.Error(),
			})
			return

		case "only pending or confirmed orders can be cancelled",
			"paid online orders require refund processing before cancellation":
			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to cancel order",
		})
		return
	}

	// 4. Return success response.
	c.JSON(http.StatusOK, gin.H{
		"message":  "Order cancelled successfully",
		"order_id": uint(id),
		"status":   "cancelled",
	})
}

