package controllers

import (
	"errors"
	"net/http"
	"strings"
"shopsphere_backend/repositories"
	"shopsphere_backend/models"
	"shopsphere_backend/services"

"github.com/gin-gonic/gin"
)



type RegisterRequest struct {
    Name     string `json:"name" binding:"required"`
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=8"`
}

type LoginRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
}


func RegisterUser(c *gin.Context) {
    var request RegisterRequest

    if err := c.ShouldBindJSON(&request); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Please provide a valid name, email and password (minimum 8 characters).",
        })
        return
    }

    request.Name = strings.TrimSpace(request.Name)
    request.Email = strings.ToLower(strings.TrimSpace(request.Email))

    if request.Name == "" {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Name cannot be empty",
        })
        return
    }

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



// func LoginUser(c *gin.Context) {
// 	var request LoginRequest

// 	if err := c.ShouldBindJSON(&request); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"error": "Invalid login data",
// 		})
// 		return
// 	}

// 	if request.Email == "" || request.Password == "" {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"error": "Email and password are required",
// 		})
// 		return
// 	}

// 	token, err := services.LoginUser(
// 		request.Email,
// 		request.Password,
// 	)

// 	if err != nil {
// 		c.JSON(http.StatusUnauthorized, gin.H{
// 			"error": "Invalid email or password",
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"message": "Login successful",
// 		"token":   token,
// 	})
// }

func LoginUser(c *gin.Context) {
	var request LoginRequest

	if err := c.ShouldBindJSON(&request); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{
        "error": "Please enter a valid email and password.",
    })
    return
}

request.Email = strings.ToLower(strings.TrimSpace(request.Email))

	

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

	// Fetch logged-in user details
	user, err := repositories.GetUserByEmail(request.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch user details",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"token":   token,
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}
