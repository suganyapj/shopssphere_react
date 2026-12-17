package controllers

import (
	"net/http"
	"shopsphere_backend/services"
	"strconv"
	"errors"
	"github.com/gin-gonic/gin"
)

type CreatePaymentRequest struct {
	OrderID uint `json:"order_id" binding:"required,gt=0"`
}

func CreatePayment(c *gin.Context) {
	var req CreatePaymentRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid order ID",
		})
		return
	}

	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	userIDFloat, ok := userIDValue.(float64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	result, err := services.CreateRazorpayOrder(
		req.OrderID,
		uint(userIDFloat),
	)

	if err != nil {
    switch {
    case errors.Is(err, services.ErrOrderNotFound):
        c.JSON(http.StatusNotFound, gin.H{
            "error": err.Error(),
        })

    case errors.Is(err, services.ErrOrderNotEligible),
        errors.Is(err, services.ErrPaymentAlreadyDone),
        errors.Is(err, services.ErrInvalidPaymentState):
        c.JSON(http.StatusConflict, gin.H{
            "error": err.Error(),
        })

    case errors.Is(err, services.ErrInvalidOrderAmount):
        c.JSON(http.StatusBadRequest, gin.H{
            "error": err.Error(),
        })

    default:
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to create Razorpay order",
        })
    }

    return
}
	c.JSON(http.StatusOK, gin.H{
		"message": "Payment order created successfully",
		"order":   result,
	})
}

type VerifyPaymentRequest struct {
	RazorpayOrderID   string `json:"razorpay_order_id" binding:"required"`
	RazorpayPaymentID string `json:"razorpay_payment_id" binding:"required"`
	RazorpaySignature string `json:"razorpay_signature" binding:"required"`
}
func VerifyPayment(c *gin.Context) {
	// 1. Check user authentication first.
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	userIDFloat, ok := userIDValue.(float64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	// 2. Validate payment request.
	var req VerifyPaymentRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid payment details",
		})
		return
	}

	// 3. Verify Razorpay payment signature.
	isValid := services.VerifyRazorpayPayment(
		req.RazorpayOrderID,
		req.RazorpayPaymentID,
		req.RazorpaySignature,
	)

	if !isValid {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Payment signature verification failed",
		})
		return
	}

	// 4. Check payment status directly with Razorpay.
	paymentStatus, method, err := services.CheckRazorpayPaymentStatus(
		req.RazorpayPaymentID,
		req.RazorpayOrderID,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to verify payment status with Razorpay",
		})
		return
	}

	if paymentStatus != "captured" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Payment has not been captured",
			"status": paymentStatus,
		})
		return
	}

	// 5. Update payment and order status.
	err = services.UpdatePaymentStatus(
		req.RazorpayOrderID,
		req.RazorpayPaymentID,
		method,
		uint(userIDFloat),
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 6. Return success response.
	c.JSON(http.StatusOK, gin.H{
		"message":        "Payment signature verified successfully",
		"payment_status": paymentStatus,
		"payment_method": method,
	})
}


func GetPaymentByOrderID(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || orderID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid order ID",
		})
		return
	}

	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	userIDFloat, ok := userIDValue.(float64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	payment, err := services.GetPaymentByOrderID(
		uint(orderID),
		uint(userIDFloat),
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Payment not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_id": payment.OrderID,
		"status":   payment.Status,
		"method":   payment.Method,
		"amount":   payment.Amount,
	})
}
func RazorpayWebhook(c *gin.Context) {
	payload, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Unable to read webhook payload",
		})
		return
	}

	signature := c.GetHeader("X-Razorpay-Signature")

	if !services.VerifyRazorpayWebhook(payload, signature) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid webhook signature",
		})
		return
	}

	eventID := c.GetHeader("X-Razorpay-Event-Id")

	event, err := services.ParseRazorpayWebhook(payload)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid webhook payload",
		})
		return
	}

	err = services.ProcessRazorpayWebhook(eventID, event)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Webhook processing failed",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Webhook processed successfully",
	})
}
