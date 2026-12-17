
package controllers

import (
	"net/http"
	"net/url"
	"os"
	"strings"
"log"
	"shopsphere_backend/services"

	"github.com/gin-gonic/gin"
)

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

func ForgotPassword(c *gin.Context) {
	var request ForgotPasswordRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Please enter a valid email address",
		})
		return
	}

	email := strings.TrimSpace(request.Email)

	rawToken, err := services.CreatePasswordReset(email)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"message": "If the account exists, a reset link will be sent.",
		})
		return
	}

	// Unknown email: return the same response without sending an email.
	if rawToken == "" {
		c.JSON(http.StatusOK, gin.H{
			"message": "If the account exists, a reset link will be sent.",
		})
		return
	}

	frontendURL := strings.TrimRight(
		os.Getenv("FRONTEND_URL"), "/",
	)

	if frontendURL == "" {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Frontend URL is not configured",
		})
		return
	}

	resetLink := frontendURL +
		"/reset-password?token=" +
		url.QueryEscape(rawToken)
if err := services.SendPasswordResetEmail(email, resetLink); err != nil {
    log.Printf("Password reset email failed: %v", err)

    c.JSON(http.StatusInternalServerError, gin.H{
        "error": "Unable to send reset email",
    })
    return
}
	

	c.JSON(http.StatusOK, gin.H{
		"message": "If the account exists, a reset link will be sent.",
	})
}

type ResetPasswordRequest struct {
    Token       string `json:"token" binding:"required"`
    NewPassword string `json:"new_password" binding:"required,min=8"`
}

func ResetPassword(c *gin.Context) {
    var request ResetPasswordRequest

    if err := c.ShouldBindJSON(&request); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Token and password of at least 8 characters are required",
        })
        return
    }

    err := services.ResetUserPassword(
        request.Token,
        request.NewPassword,
    )

    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid or expired reset link",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Password reset successful. Please log in.",
    })
}
