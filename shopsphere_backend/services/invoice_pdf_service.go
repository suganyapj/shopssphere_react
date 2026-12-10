
package services

import (
	"bytes"
	"fmt"
	"os"

	"shopsphere_backend/config"
	"shopsphere_backend/models"

	"github.com/go-pdf/fpdf"
)

func GenerateInvoicePDF(orderID uint, userID uint, isAdmin bool) ([]byte, error) {

	var invoice models.Invoice

	invoiceQuery := config.DB.Where("order_id = ?", orderID)

	if !isAdmin {
		invoiceQuery = invoiceQuery.Where("user_id = ?", userID)
	}

	if err := invoiceQuery.First(&invoice).Error; err != nil {
		return nil, err
	}

	// 2. Fetch order with products
	var order models.Order

	orderQuery := config.DB.
		Preload("Items.Product").
		Where("id = ?", orderID)

	if !isAdmin {
		orderQuery = orderQuery.Where("user_id = ?", userID)
	}

	if err := orderQuery.First(&order).Error; err != nil {
		return nil, err
	}

	// 3. Fetch actual customer, not the admin
	var user models.User

	if err := config.DB.First(&user, order.UserID).Error; err != nil {
		return nil, err
	}

	// 4. Create PDF
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.AddPage()

	// Add logo if the image exists
	logoPath := "assets/shopsphere-logo.png"

	if _, err := os.Stat(logoPath); err == nil {
		pdf.ImageOptions(
			logoPath,
			150, 15, 35, 0,
			false,
			fpdf.ImageOptions{
				ImageType: "PNG",
				ReadDpi:   true,
			},
			0,
			"",
		)
	}

	// Shop heading
	pdf.SetFont("Arial", "B", 22)
	pdf.Cell(180, 12, "SHOPSPHERE")
	pdf.Ln(14)

	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(180, 10, "TAX INVOICE")
	pdf.Ln(12)

	// Invoice details
	pdf.SetFont("Arial", "", 11)

	pdf.Cell(180, 7, fmt.Sprintf("Invoice Number: %s", invoice.InvoiceNumber))
	pdf.Ln(7)

	pdf.Cell(180, 7, fmt.Sprintf("Order ID: %d", order.ID))
	pdf.Ln(7)

	pdf.Cell(180, 7, fmt.Sprintf("Invoice Date: %s", invoice.CreatedAt.Format("02-01-2006")))
	pdf.Ln(7)

	pdf.Cell(180, 7, fmt.Sprintf("Payment Method: %s", invoice.PaymentMethod))
	pdf.Ln(12)

	// Customer details
	pdf.SetFont("Arial", "B", 13)
	pdf.Cell(180, 8, "Customer Details")
	pdf.Ln(9)

	pdf.SetFont("Arial", "", 11)
	pdf.Cell(180, 7, fmt.Sprintf("Name: %s", user.Name))
	pdf.Ln(7)

	pdf.Cell(180, 7, fmt.Sprintf("Email: %s", user.Email))
	pdf.Ln(7)

	// Delivery address
	pdf.SetFont("Arial", "B", 13)
	pdf.Cell(180, 8, "Delivery Address")
	pdf.Ln(9)

	pdf.SetFont("Arial", "", 11)
	pdf.Cell(180, 7, order.Address.FullName)
	pdf.Ln(7)

	pdf.Cell(180, 7, order.Address.House+", "+order.Address.Street)
	pdf.Ln(7)

	pdf.Cell(180, 7, fmt.Sprintf(
		"%s, %s - %s",
		order.Address.City,
		order.Address.State,
		order.Address.PinCode,
	))
	pdf.Ln(7)

	pdf.Cell(180, 7, "Phone: "+order.Address.Phone)
	pdf.Ln(12)

	// Product table
	pdf.SetFont("Arial", "B", 13)
	pdf.Cell(180, 8, "Ordered Products")
	pdf.Ln(10)

	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(75, 8, "Product", "1", 0, "L", false, 0, "")
	pdf.CellFormat(25, 8, "Quantity", "1", 0, "C", false, 0, "")
	pdf.CellFormat(35, 8, "Unit Price", "1", 0, "R", false, 0, "")
	pdf.CellFormat(40, 8, "Subtotal", "1", 1, "R", false, 0, "")

	pdf.SetFont("Arial", "", 10)

	for _, item := range order.Items {
		subtotal := item.Price * float64(item.Quantity)

		pdf.CellFormat(75, 8, item.Product.Name, "1", 0, "L", false, 0, "")
		pdf.CellFormat(25, 8, fmt.Sprintf("%d", item.Quantity), "1", 0, "C", false, 0, "")
		pdf.CellFormat(35, 8, fmt.Sprintf("%.2f", item.Price), "1", 0, "R", false, 0, "")
		pdf.CellFormat(40, 8, fmt.Sprintf("%.2f", subtotal), "1", 1, "R", false, 0, "")
	}

	pdf.Ln(8)

	// Grand total
	pdf.SetFont("Arial", "B", 15)
	pdf.Cell(175, 10, fmt.Sprintf(
		"Total Amount: %s %.2f",
		invoice.Currency,
		invoice.Amount,
	))
	pdf.Ln(15)

	// Footer
	pdf.SetFont("Arial", "I", 10)
	pdf.CellFormat(180, 8, "Thank you for shopping with ShopSphere!", "", 1, "C", false, 0, "")

	// Generate PDF bytes
	var buffer bytes.Buffer

	if err := pdf.Output(&buffer); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}
