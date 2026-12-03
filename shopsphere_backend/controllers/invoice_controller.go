
package controllers

import (
	"net/http"
	"strconv"
"fmt"
	"shopsphere_backend/services"

	"github.com/gin-gonic/gin"
)

func GetInvoice(c *gin.Context) {
	// Read order ID from URL
	orderID, err := strconv.ParseUint(c.Param("orderId"), 10, 32)
	if err != nil || orderID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid order ID",
		})
		return
	}

	// Get authenticated user ID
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

	// Retrieve invoice
	invoice, err := services.GetInvoiceByOrderID(
		uint(orderID),
		uint(userIDFloat),
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Invoice not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Invoice retrieved successfully",
		"invoice": invoice,
	})
}

func DownloadInvoicePDF(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("orderId"), 10, 32)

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

	pdfBytes, err := services.GenerateInvoicePDF(
		uint(orderID),
		uint(userIDFloat),
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Invoice not found or PDF generation failed",
		})
		return
	}

	c.Header("Content-Disposition",
		fmt.Sprintf("attachment; filename=invoice-%d.pdf", orderID))
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}
