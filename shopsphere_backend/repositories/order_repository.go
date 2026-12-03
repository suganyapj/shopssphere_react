package repositories

import (
	"errors"
	"shopsphere_backend/config"
	"shopsphere_backend/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func CreateOrder(order *models.Order) error {
    result := config.DB.Create(order)
    return result.Error
}

func GetOrdersByUserID(userID uint) ([]models.Order, error) {
    var orders []models.Order

    result := config.DB.
        Preload("Items").
        Where("user_id = ?", userID).
        Order("created_at DESC").
        Find(&orders)

    return orders, result.Error
}

func GetOrderByID(orderID uint) (models.Order, error) {
    var order models.Order

    result := config.DB.
        Preload("Items").
        First(&order, orderID)

    return order, result.Error
}

func GetPendingOrdersByUserID(userID uint) ([]models.Order, error) {
    var orders []models.Order

    err := config.DB.
        Preload("Items").
        Where(
            "user_id = ? AND status = ? AND payment_status = ?",
            userID,
            "pending",
            "unpaid",
        ).
        Order("created_at DESC").
        Find(&orders).Error

    return orders, err
}
func UpdateOrderStatus(orderID uint, status string) error {
    return config.DB.Transaction(func(tx *gorm.DB) error {

        var order models.Order

        // Lock the order row.
        result := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
            Preload("Items").
            First(&order, orderID)

        if result.Error != nil {
            return result.Error
        }

        // Validate allowed status transitions.
        switch order.Status {

        case "pending":
            if status != "confirmed" && status != "cancelled" {
                return errors.New("pending order can only be confirmed or cancelled")
            }

        case "confirmed":
            if status != "shipped" && status != "cancelled" {
                return errors.New("confirmed order can only be shipped or cancelled")
            }

        case "shipped":
            if status != "delivered" {
                return errors.New("shipped order can only be delivered")
            }

        case "delivered":
            return errors.New("delivered order cannot be updated")

        case "cancelled":
            return errors.New("cancelled order cannot be updated")

        default:
            return errors.New("invalid current order status")
        }

        // Restore stock when an eligible order is cancelled.
        if status == "cancelled" {
            for _, item := range order.Items {
                result := tx.Model(&models.Product{}).
                    Where("id = ?", item.ProductID).
                    UpdateColumn(
                        "stock",
                        gorm.Expr("stock + ?", item.Quantity),
                    )

                if result.Error != nil {
                    return result.Error
                }

                if result.RowsAffected == 0 {
                    return errors.New("product not found while restoring stock")
                }
            }
        }

        // Update status after successful validation and stock restoration.
        return tx.Model(&order).Update("status", status).Error
    })
}






