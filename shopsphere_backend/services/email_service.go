
package services

import (
	"fmt"
	"net/smtp"
	"os"
)

func SendPasswordResetEmail(toEmail, resetLink string) error {
	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")
	sender := os.Getenv("SMTP_EMAIL")
	password := os.Getenv("SMTP_PASSWORD")

	if host == "" || port == "" || sender == "" || password == "" {
		return fmt.Errorf("SMTP configuration is incomplete")
	}

	auth := smtp.PlainAuth("", sender, password, host)

	subject := "Subject: ShopSphere Password Reset\r\n"
	body := fmt.Sprintf(
		"Hello,\r\n\r\n"+
			"We received a request to reset your ShopSphere password.\r\n"+
			"Use the link below to create a new password:\r\n\r\n"+
			"%s\r\n\r\n"+
			"This link expires in 15 minutes.\r\n"+
			"If you did not request this, you can ignore this email.\r\n",
		resetLink,
	)

	message := []byte(
		"To: " + toEmail + "\r\n" +
			"From: ShopSphere <" + sender + ">\r\n" +
			subject +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/plain; charset=UTF-8\r\n\r\n" +
			body,
	)

	return smtp.SendMail(
		host+":"+port,
		auth,
		sender,
		[]string{toEmail},
		message,
	)
}
