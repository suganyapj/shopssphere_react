package repositories

import (
    "shopsphere_backend/config"
    "shopsphere_backend/models"
	"time"
)

func CreatePasswordResetToken(token *models.PasswordResetToken) error {
    return config.DB.Create(token).Error
}
func GetPasswordResetToken(tokenHash string) (models.PasswordResetToken, error) {
    var token models.PasswordResetToken

    err := config.DB.Where("token_hash = ?", tokenHash).
        First(&token).Error

    return token, err
}
func InvalidatePreviousResetTokens(userID uint) error {
    return config.DB.Model(&models.PasswordResetToken{}).
        Where("user_id = ? AND used_at IS NULL", userID).
        Update("used_at", time.Now()).Error
}

func UpdatePasswordResetToken(token *models.PasswordResetToken) error {
    return config.DB.Save(token).Error
}