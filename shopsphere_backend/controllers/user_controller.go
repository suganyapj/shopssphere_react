
package controllers

import (
    "errors"
    "net/http"

    "shopsphere_backend/models"
    "shopsphere_backend/services"

    "github.com/gin-gonic/gin"
)

type RegisterRequest struct {
    Name     string `json:"name"`
    Email    string `json:"email"`
    Password string `json:"password"`
}
type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

func RegisterUser(c *gin.Context) {
    var request RegisterRequest

    // Read registration JSON
    if err := c.ShouldBindJSON(&request); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid registration data",
        })
        return
    }

    // Basic required-field validation
    if request.Name == "" || request.Email == "" || request.Password == "" {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Name, email and password are required",
        })
        return
    }

    // Register user
	 user := models.User{
        Name:     request.Name,
        Email:    request.Email,
        Password: request.Password,
    }

    err := services.RegisterUser(&user)

    if err != nil {
        if errors.Is(err, services.ErrEmailAlreadyExists) {
            c.JSON(http.StatusConflict, gin.H{
                "error": "Email already registered",
            })
            return
        }

        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to register user",
        })
        return
    }

    // Never return the password or password hash
    c.JSON(http.StatusCreated, gin.H{
        "message": "User registered successfully",
        "user": gin.H{
            "id":    user.ID,
            "name":  user.Name,
            "email": user.Email,
            "role":  user.Role,
        },
    })
}

func LoginUser(c *gin.Context) {
    var request LoginRequest

    if err := c.ShouldBindJSON(&request); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid login data",
        })
        return
    }

    if request.Email == "" || request.Password == "" {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Email and password are required",
        })
        return
    }

    token, err := services.LoginUser(
        request.Email,
        request.Password,
    )

    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "Invalid email or password",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Login successful",
        "token":   token,
    })
}

