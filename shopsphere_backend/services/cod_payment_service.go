package services

import (
	"errors"

	"shopsphere_backend/config"
	"shopsphere_backend/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func CollectCODPayment(orderID uint) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		var order models.Order

		// Lock the order to prevent simultaneous collection requests.
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&order, orderID).Error

		if err != nil {
			return err
		}

		// Only COD orders can use this operation.
		if order.PaymentMethod != "cod" {
			return errors.New("order is not a COD order")
		}

		// Cash can be collected only after delivery.
		if order.Status != "delivered" {
			return errors.New("COD order must be delivered first")
		}

		if order.PaymentStatus == "paid" {
			return errors.New("COD payment already collected")
		}

		if order.PaymentStatus != "unpaid" {
			return errors.New("invalid COD payment status")
		}

		// Mark the order as paid.
		if err := tx.Model(&order).
			Update("payment_status", "paid").Error; err != nil {
			return err
		}

		// Create an invoice using the existing invoice service.
		codPayment := models.Payment{
			OrderID:  order.ID,
			UserID:   order.UserID,
			Amount:   order.TotalAmount,
			Currency: "INR",
			Status:   "paid",
			Method:   "cod",
		}

		return CreateInvoice(tx, order, codPayment)
	})
}
