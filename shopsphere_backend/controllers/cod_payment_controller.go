package controllers

import (
	"net/http"
	"strconv"

	"shopsphere_backend/services"

	"github.com/gin-gonic/gin"
)

func CollectCODPayment(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)

	if err != nil || orderID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid order ID",
		})
		return
	}

	err = services.CollectCODPayment(uint(orderID))

	if err != nil {
		switch err.Error() {
		case "order is not a COD order",
			"COD order must be delivered first",
			"COD payment already collected",
			"invalid COD payment status":

			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to collect COD payment",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "COD payment collected and invoice generated",
	})
}
