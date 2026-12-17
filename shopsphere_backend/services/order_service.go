package services

import (
	"errors"

	"gorm.io/gorm"
	"shopsphere_backend/config"
	"shopsphere_backend/models"
	"shopsphere_backend/repositories"
)

func CreateOrder(order *models.Order) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {

		var totalAmount float64

		for i := range order.Items {
			var product models.Product

			err := tx.First(&product, order.Items[i].ProductID).Error
			if err != nil {
				return errors.New("product not found")
			}

			quantity := order.Items[i].Quantity

			if quantity <= 0 {
				return errors.New("invalid product quantity")
			}

			// Deduct stock only if enough stock is available.
			result := tx.Model(&models.Product{}).
				Where("id = ? AND stock >= ?", product.ID, quantity).
				UpdateColumn("stock", gorm.Expr("stock - ?", quantity))

			if result.Error != nil {
				return result.Error
			}

			if result.RowsAffected == 0 {
				return errors.New("insufficient stock")
			}

			// Always use the database product price.
			order.Items[i].Price = product.Price
			totalAmount += product.Price * float64(quantity)
		}

		order.TotalAmount = totalAmount
		order.Status = "pending"

		if err := tx.Create(order).Error; err != nil {
			return err
		}

		return nil
	})
}
func SameOrderItems(existingItems []models.OrderItem, newItems []models.OrderItem) bool {
	if len(existingItems) != len(newItems) {
		return false
	}

	existingMap := make(map[uint]int)

	for _, item := range existingItems {
		existingMap[item.ProductID] = item.Quantity
	}

	for _, item := range newItems {
		if existingMap[item.ProductID] != item.Quantity {
			return false
		}
	}

	return true
}
func GetOrCreateOrder(order *models.Order) error {
    existingOrders, err := repositories.GetPendingOrdersByUserID(order.UserID)

    if err != nil {
        return err
    }

    // Reuse only when cart, address and payment method match.
    for _, existingOrder := range existingOrders {

        sameItems := SameOrderItems(existingOrder.Items, order.Items)
        sameAddress := existingOrder.Address == order.Address
        samePaymentMethod := existingOrder.PaymentMethod == order.PaymentMethod

        if sameItems && sameAddress && samePaymentMethod {
            *order = existingOrder
            return nil
        }
    }

    // No matching pending order found.
    // Create a new order and deduct stock once.
    return CreateOrder(order)
}

func GetOrdersByUserID(userID uint) ([]models.Order, error) {
	return repositories.GetOrdersByUserID(userID)
}
func GetAllOrders() ([]models.Order, error) {
	return repositories.GetAllOrders()
}
func GetOrderByID(orderID uint) (models.Order, error) {
	return repositories.GetOrderByID(orderID)
}

func UpdateOrderStatus(orderID uint, status string) error {
	return repositories.UpdateOrderStatus(orderID, status)
}
func CancelOrderByUserID(userID uint, orderID uint) error {
    return repositories.CancelOrderByUserID(userID, orderID)
}