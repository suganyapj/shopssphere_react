
package services

import (
	"bytes"
	"fmt"

	"shopsphere_backend/config"
	"shopsphere_backend/models"

	"github.com/go-pdf/fpdf"
)

func GenerateInvoicePDF(orderID uint, userID uint) ([]byte, error) {

	var invoice models.Invoice

	err := config.DB.
		Where("order_id = ? AND user_id = ?", orderID, userID).
		First(&invoice).Error

	if err != nil {
		return nil, err
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Shop name
	pdf.SetFont("Arial", "B", 20)
	pdf.Cell(190, 12, "SHOPSPHERE")
	pdf.Ln(15)

	// Invoice heading
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(190, 10, "TAX INVOICE")
	pdf.Ln(15)

	// Invoice details
	pdf.SetFont("Arial", "", 12)

	pdf.Cell(190, 8, fmt.Sprintf("Invoice Number: %s", invoice.InvoiceNumber))
	pdf.Ln(8)

	pdf.Cell(190, 8, fmt.Sprintf("Order ID: %d", invoice.OrderID))
	pdf.Ln(8)

	pdf.Cell(190, 8, fmt.Sprintf("Customer ID: %d", invoice.UserID))
	pdf.Ln(8)

	pdf.Cell(190, 8, fmt.Sprintf("Invoice Date: %s", invoice.CreatedAt.Format("02-01-2006")))
	pdf.Ln(8)

	pdf.Cell(190, 8, fmt.Sprintf("Payment Method: %s", invoice.PaymentMethod))
	pdf.Ln(15)

	// Total amount
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(190, 10, fmt.Sprintf(
		"Total Amount: %s %.2f",
		invoice.Currency,
		invoice.Amount,
	))

	var buffer bytes.Buffer

	if err := pdf.Output(&buffer); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}
