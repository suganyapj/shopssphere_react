package services

import (
	"errors"
	"os"
	"shopsphere_backend/models"
	"shopsphere_backend/repositories"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var ErrEmailAlreadyExists = errors.New("email already exists")

func RegisterUser(user *models.User) error {

    // Check whether email already exists
    existingUser, err := repositories.GetUserByEmail(user.Email)

    if err == nil && existingUser.ID != 0 {
        return ErrEmailAlreadyExists
    }

    // Hash the password
    hashedPassword, err := bcrypt.GenerateFromPassword(
        []byte(user.Password),
        bcrypt.DefaultCost,
    )

    if err != nil {
        return err
    }

    // Store hashed password
    user.Password = string(hashedPassword)

    // Set default role
    user.Role = "customer"

    // Save user in database
    return repositories.CreateUser(user)
}

func LoginUser(email, password string) (string, error) {
    // Find user by email
    user, err := repositories.GetUserByEmail(email)
    if err != nil {
        return "", errors.New("invalid email or password")
    }

    // Verify password
    err = bcrypt.CompareHashAndPassword(
        []byte(user.Password),
        []byte(password),
    )

    if err != nil {
        return "", errors.New("invalid email or password")
    }

    // Create JWT claims
    claims := jwt.MapClaims{
        "user_id": user.ID,
        "email":   user.Email,
        "role":    user.Role,
        "exp":     time.Now().Add(24 * time.Hour).Unix(),
    }

    // Generate JWT token
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

    secret := os.Getenv("JWT_SECRET")

    tokenString, err := token.SignedString([]byte(secret))
    if err != nil {
        return "", err
    }

    return tokenString, nil
}

