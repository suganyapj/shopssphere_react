package services

import (
	"errors"
	"fmt"
	"os"
	"shopsphere_backend/config"
	"shopsphere_backend/models"

	"github.com/razorpay/razorpay-go"
	"github.com/razorpay/razorpay-go/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var RazorpayClient *razorpay.Client

func InitRazorpay() {
	keyID := os.Getenv("RAZORPAY_KEY_ID")
	keySecret := os.Getenv("RAZORPAY_KEY_SECRET")

	RazorpayClient = razorpay.NewClient(keyID, keySecret)
}
func CreateRazorpayOrder(shopOrderID uint, userID uint) (map[string]interface{}, error) {
	var order models.Order

	err := config.DB.Preload("Items").
		Where("id = ? AND user_id = ?", shopOrderID, userID).
		First(&order).Error

	if err != nil {
		return nil, errors.New("order not found")
	}

	if order.Status != "pending" {
		return nil, errors.New("only pending orders can be paid")
	}

	if order.TotalAmount <= 0 {
		return nil, errors.New("invalid order amount")
	}

	amountInPaise := int64(order.TotalAmount * 100)

	data := map[string]interface{}{
		"amount":   amountInPaise,
		"currency": "INR",
		"receipt":  fmt.Sprintf("shopsphere_order_%d", order.ID),
	}

	result, err := RazorpayClient.Order.Create(data, nil)
	if err != nil {
		return nil, err
	}

	payment := models.Payment{
		OrderID:         order.ID,
		UserID:          userID,
		RazorpayOrderID: result["id"].(string),
		Amount:          order.TotalAmount,
		Currency:        "INR",
		Status:          "created",
	}

	if err := config.DB.Create(&payment).Error; err != nil {
		return nil, err
	}

	return result, nil

}

func VerifyRazorpayPayment(
	razorpayOrderID string,
	razorpayPaymentID string,
	razorpaySignature string,
) bool {
	keySecret := os.Getenv("RAZORPAY_KEY_SECRET")

	queryParams := map[string]interface{}{
		"razorpay_order_id":   razorpayOrderID,
		"razorpay_payment_id": razorpayPaymentID,
	}

	return utils.VerifyPaymentSignature(
		queryParams,
		razorpaySignature,
		keySecret,
	)
}

func UpdatePaymentStatus(
	razorpayOrderID string,
	razorpayPaymentID string,	method string,

	userID uint,
) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		var payment models.Payment

		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(
				"razorpay_order_id = ? AND user_id = ?",
				razorpayOrderID,
				userID,
			).
			First(&payment).Error

		if err != nil {
			return err
		}

		if payment.Status == "paid" {
			return errors.New("payment already completed")
		}

		if payment.Status != "created" {
			return errors.New("invalid payment status")
		}

		var order models.Order

		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(
				"id = ? AND user_id = ? AND status = ?",
				payment.OrderID,
				userID,
				"pending",
			).
			First(&order).Error

		if err != nil {
			return errors.New("order is not eligible for payment")
		}

		result := tx.Model(&payment).Updates(map[string]interface{}{
			"razorpay_payment_id": razorpayPaymentID,
			"status":              "paid",
			"method":              method,
		})

		if result.Error != nil {
			return result.Error
		}
		return tx.Model(&order).Update("payment_status", "paid").Error
	})
}


func CheckRazorpayPaymentStatus(
	paymentID string,
	expectedOrderID string,
) (string, string, error) {
	result, err := RazorpayClient.Payment.Fetch(
		paymentID,
		nil,
		nil,
	)

	if err != nil {
		return "", "", err
	}

	actualOrderID, ok := result["order_id"].(string)
	if !ok || actualOrderID != expectedOrderID {
		return "", "", errors.New("payment order ID mismatch")
	}

	status, ok := result["status"].(string)
	if !ok {
		return "", "", errors.New("unable to read payment status")
	}

	method, ok := result["method"].(string)
	if !ok || method == "" {
		return "", "", errors.New("unable to read payment method")
	}

	return status, method, nil
}

func GetPaymentByOrderID(orderID uint, userID uint) (models.Payment, error) {
	var payment models.Payment

	err := config.DB.
		Where("order_id = ? AND user_id = ?", orderID, userID).
		First(&payment).Error

	return payment, err
}
