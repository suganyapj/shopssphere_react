package services

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
func GetExistingPayment(orderID uint, userID uint) (models.Payment, error) {
    var payment models.Payment

    err := config.DB.
        Where("order_id = ? AND user_id = ?", orderID, userID).
        First(&payment).Error

    return payment, err
}

func CreateRazorpayOrder(shopOrderID uint, userID uint) (map[string]interface{}, error) {
	var order models.Order

	err := config.DB.Preload("Items").
		Where("id = ? AND user_id = ?", shopOrderID, userID).
		First(&order).Error

	if err != nil {
		return nil, errors.New("order not found")
	}

	if order.Status != "pending" ||
		(order.PaymentStatus != "unpaid" && order.PaymentStatus != "failed") {
		return nil, errors.New("order is not eligible for payment")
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

	existingPayment, err := GetExistingPayment(shopOrderID, userID)

	if err == nil {
		if existingPayment.Status == "paid" {
			return nil, errors.New("payment already completed")
		}

		// Reuse the existing Razorpay order for a pending payment.
		if existingPayment.Status == "created" {
			return map[string]interface{}{
				"id":       existingPayment.RazorpayOrderID,
				"amount":   int64(existingPayment.Amount * 100),
				"currency": existingPayment.Currency,
				"receipt":  fmt.Sprintf("shopsphere_order_%d", order.ID),
			}, nil
		}

		// Create a fresh Razorpay order after a failed payment.
		if existingPayment.Status == "failed" {
			result, err := RazorpayClient.Order.Create(data, nil)
			if err != nil {
				return nil, err
			}

			razorpayOrderID, ok := result["id"].(string)
			if !ok {
				return nil, errors.New("invalid Razorpay order response")
			}

			err = config.DB.Model(&existingPayment).Updates(map[string]interface{}{
				"razorpay_order_id":   razorpayOrderID,
				"razorpay_payment_id": "",
				"status":              "created",
				"method":              "",
			}).Error

			if err != nil {
				return nil, err
			}

			if err := config.DB.Model(&order).
				Update("payment_status", "unpaid").Error; err != nil {
				return nil, err
			}

			return result, nil
		}

		return nil, errors.New("invalid payment status")
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Create the first Razorpay order.
	result, err := RazorpayClient.Order.Create(data, nil)
	if err != nil {
		return nil, err
	}

	razorpayOrderID, ok := result["id"].(string)
	if !ok {
		return nil, errors.New("invalid Razorpay order response")
	}

	payment := models.Payment{
		OrderID:         order.ID,
		UserID:          userID,
		RazorpayOrderID: razorpayOrderID,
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
			   if payment.RazorpayPaymentID == razorpayPaymentID {
        // Same payment was already processed successfully.
        // Treat this repeated request as success.
        return nil
    }

    return errors.New("payment already completed with a different payment")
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

// Update the local payment object
payment.RazorpayPaymentID = razorpayPaymentID
payment.Status = "paid"
payment.Method = method

// Mark the order as paid
if err := tx.Model(&order).
    Update("payment_status", "paid").Error; err != nil {
    return err
}

// Create invoice in the same database transaction
return CreateInvoice(tx, order, payment)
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


func VerifyRazorpayWebhook(
    payload []byte,
    webhookSignature string,
) bool {
    webhookSecret := os.Getenv("RAZORPAY_WEBHOOK_SECRET")

    if webhookSecret == "" || webhookSignature == "" {
        return false
    }

    mac := hmac.New(sha256.New, []byte(webhookSecret))
    mac.Write(payload)

    expectedSignature := hex.EncodeToString(mac.Sum(nil))

    return hmac.Equal(
        []byte(expectedSignature),
        []byte(webhookSignature),
    )
}

type RazorpayWebhookPayload struct {
    Event string `json:"event"`
    Payload struct {
        Payment struct {
            Entity struct {
                ID      string `json:"id"`
                OrderID string `json:"order_id"`
                Method  string `json:"method"`
                Status  string `json:"status"`
            } `json:"entity"`
        } `json:"payment"`
    } `json:"payload"`
}
func ParseRazorpayWebhook(payload []byte) (RazorpayWebhookPayload, error) {
    var event RazorpayWebhookPayload

    err := json.Unmarshal(payload, &event)
    if err != nil {
        return event, err
    }

    return event, nil
}

func ProcessRazorpayWebhook(
    eventID string,
    event RazorpayWebhookPayload,
) error {

    if eventID == "" {
        return errors.New("missing webhook event ID")
    }

    return config.DB.Transaction(func(tx *gorm.DB) error {

        // 1. Register the event and prevent duplicate processing.
        webhookEvent := models.WebhookEvent{
            EventID:   eventID,
            EventType: event.Event,
        }

        result := tx.Clauses(clause.OnConflict{
            DoNothing: true,
        }).Create(&webhookEvent)

        if result.Error != nil {
            return result.Error
        }

        // Event already processed.
        if result.RowsAffected == 0 {
            return nil
        }

        // 2. Read payment details.
        razorpayPayment := event.Payload.Payment.Entity

        if razorpayPayment.ID == "" || razorpayPayment.OrderID == "" {
            return errors.New("invalid payment details in webhook")
        }

        var payment models.Payment

        err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
            Where("razorpay_order_id = ?", razorpayPayment.OrderID).
            First(&payment).Error

        if err != nil {
            return err
        }

        var order models.Order

        err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
            First(&order, payment.OrderID).Error

        if err != nil {
            return err
        }

        // 3. Process captured payment.
        if event.Event == "payment.captured" {

            if payment.Status == "paid" {
                if payment.RazorpayPaymentID == razorpayPayment.ID {
                    return nil
                }
                return errors.New("different payment already completed")
            }

            if payment.Status != "created" {
                return errors.New("payment is not eligible for capture")
            }

            if razorpayPayment.Status != "captured" {
                return errors.New("payment is not captured")
            }
if err := tx.Model(&payment).Updates(map[string]interface{}{
    "razorpay_payment_id": razorpayPayment.ID,
    "status":              "paid",
    "method":              razorpayPayment.Method,
}).Error; err != nil {
    return err
}

// Update local payment object
payment.RazorpayPaymentID = razorpayPayment.ID
payment.Status = "paid"
payment.Method = razorpayPayment.Method

// Update order payment status
if err := tx.Model(&order).
    Update("payment_status", "paid").Error; err != nil {
    return err
}

// Create invoice
return CreateInvoice(tx, order, payment)
          
        }

        // 4. Process failed payment.
        if event.Event == "payment.failed" {

            if payment.Status == "paid" {
                return nil
            }

            if payment.Status != "created" {
                return nil
            }

            if err := tx.Model(&payment).Updates(map[string]interface{}{
                "razorpay_payment_id": razorpayPayment.ID,
                "status":              "failed",
                "method":              razorpayPayment.Method,
            }).Error; err != nil {
                return err
            }

            return tx.Model(&order).
                Update("payment_status", "failed").Error
        }

        return nil
    })
}