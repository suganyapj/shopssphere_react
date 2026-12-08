package services

import (
	"fmt"
	"shopsphere_backend/config"
	"shopsphere_backend/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func CreateInvoice(tx *gorm.DB, order models.Order, payment models.Payment) error {

	if payment.Status != "paid" {
		return fmt.Errorf("cannot create invoice for unpaid payment")
	}

	currency := payment.Currency
	if currency == "" {
		currency = "INR"
	}

	invoice := models.Invoice{
		InvoiceNumber: fmt.Sprintf("INV-%06d", order.ID),
		OrderID:       order.ID,
		UserID:        order.UserID,
		Amount:        order.TotalAmount,
		Currency:      currency,
		PaymentMethod: payment.Method,
	}

	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "order_id"}},
		DoNothing: true,
	}).Create(&invoice).Error
}

func GetInvoiceByOrderID(orderID uint, userID uint) (models.Invoice, error) {
	var invoice models.Invoice

	err := config.DB.
		Where("order_id = ? AND user_id = ?", orderID, userID).
		First(&invoice).Error

	return invoice, err
}

func GetInvoiceByOrderIDWithRole(orderID uint, userID uint, isAdmin bool) (models.Invoice, error) {
	var invoice models.Invoice

	query := config.DB.Where("order_id = ?", orderID)

	if !isAdmin {
		query = query.Where("user_id = ?", userID)
	}

	err := query.First(&invoice).Error
	return invoice, err
}
