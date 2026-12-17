
package services

import (
	"gorm.io/gorm"
    "crypto/rand"
    "crypto/sha256"
    "encoding/hex"
    "time"
	"errors"
"strings"
"shopsphere_backend/config"
"gorm.io/gorm/clause"
"golang.org/x/crypto/bcrypt"
"shopsphere_backend/models"
"shopsphere_backend/repositories"
)

// GenerateResetToken creates a secure random password reset token.
func GenerateResetToken() (string, string, error) {

    // Generate 32 random bytes.
    randomBytes := make([]byte, 32)

    _, err := rand.Read(randomBytes)
    if err != nil {
        return "", "", err
    }

    // Convert random bytes into a readable hexadecimal token.
    rawToken := hex.EncodeToString(randomBytes)

    // Hash the token using SHA-256.
    hash := sha256.Sum256([]byte(rawToken))
    tokenHash := hex.EncodeToString(hash[:])

    return rawToken, tokenHash, nil
}

// ResetTokenExpiry sets the token validity to 15 minutes.
func ResetTokenExpiry() time.Time {
    return time.Now().Add(15 * time.Minute)
}


func CreatePasswordReset(email string) (string, error) {

    // 1. Find customer by email
    user, err := repositories.GetUserByEmail(strings.TrimSpace(email))
    if err != nil {
        // Don't reveal whether the email exists
        return "", nil
    }

    // 2. Generate raw token and its hash
    rawToken, tokenHash, err := GenerateResetToken()
    if err != nil {
        return "", err
    }

    // 3. Create reset token record
    resetToken := models.PasswordResetToken{
        UserID:    user.ID,
        TokenHash: tokenHash,
        ExpiresAt: ResetTokenExpiry(),
    }
	if err := repositories.InvalidatePreviousResetTokens(user.ID); err != nil {
    return "", err
}

    // 4. Save token hash in PostgreSQL
    if err := repositories.CreatePasswordResetToken(&resetToken); err != nil {
        return "", errors.New("failed to save password reset token")
    }

    // Return raw token for creating the email link
    return rawToken, nil
}

func ResetUserPassword(rawToken, newPassword string) error {
	if len(newPassword) < 8 {
		return errors.New("password must contain at least 8 characters")
	}

	// Hash the token received from the reset link.
	hash := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(hash[:])

	return config.DB.Transaction(func(tx *gorm.DB) error {
		var resetToken models.PasswordResetToken

		// Lock the token record to prevent simultaneous reuse.
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("token_hash = ?", tokenHash).
			First(&resetToken).Error

		if err != nil {
			return errors.New("invalid or expired reset link")
		}

		if resetToken.UsedAt != nil ||
			!time.Now().Before(resetToken.ExpiresAt) {
			return errors.New("invalid or expired reset link")
		}

		// Hash the new password.
		passwordHash, err := bcrypt.GenerateFromPassword(
			[]byte(newPassword),
			bcrypt.DefaultCost,
		)
		if err != nil {
			return err
		}

		// Update the customer's password.
		result := tx.Model(&models.User{}).
			Where("id = ?", resetToken.UserID).
			Update("password", string(passwordHash))

		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errors.New("user not found")
		}

		// Mark every reset token for this user as used.
		now := time.Now()
		return tx.Model(&models.PasswordResetToken{}).
			Where("user_id = ? AND used_at IS NULL", resetToken.UserID).
			Update("used_at", now).Error
	})
}


func InvalidatePreviousResetTokens(userID uint) error {
    return config.DB.Model(&models.PasswordResetToken{}).
        Where("user_id = ? AND used_at IS NULL", userID).
        Update("used_at", time.Now()).Error
}

