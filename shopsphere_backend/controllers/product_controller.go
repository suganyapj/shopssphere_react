package controllers

import (
	"net/http"
	"strconv"
"strings"
	"errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"shopsphere_backend/models"
	"shopsphere_backend/repositories"
	"shopsphere_backend/services")

func GetAllProducts(c *gin.Context) {
	// Default pagination values
	page := 1
	limit := 40

	// Read page parameter
	if value := c.Query("page"); value != "" {
		parsedPage, err := strconv.Atoi(value)
		if err != nil || parsedPage < 1 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid page number",
			})
			return
		}
		page = parsedPage
	}

	// Read limit parameter
	if value := c.Query("limit"); value != "" {
		parsedLimit, err := strconv.Atoi(value)
		if err != nil || parsedLimit < 1 || parsedLimit > 100 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Limit must be between 1 and 100",
			})
			return
		}
		limit = parsedLimit
	}

	search := c.Query("search")
	category := c.Query("category")

	products, total, err := services.GetAllProducts(
		page,
		limit,
		search,
		category,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch products",
		})
		return
	}

	totalPages := (total + int64(limit) - 1) / int64(limit)

	c.JSON(http.StatusOK, gin.H{
		"products": products,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}

// GET /api/products/:id
func GetProductByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid product ID",
		})
		return
	}

	product, err := services.GetProductByID(id)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Product not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"product": product,
	})
}

// POST /api/products
func CreateProduct(c *gin.Context) {
	var product models.Product

	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Product validation failed",
			"details": err.Error(),
		})
		return
	}
	product.Name = strings.TrimSpace(product.Name)
product.Category = strings.TrimSpace(product.Category)
product.Image = strings.TrimSpace(product.Image)
product.Description = strings.TrimSpace(product.Description)

if product.Name == "" ||
    product.Category == "" ||
    product.Image == "" ||
    product.Description == "" {

    c.JSON(http.StatusBadRequest, gin.H{
        "error": "Product fields cannot contain only spaces",
    })
    return
}
	if err := services.CreateProduct(&product); err != nil {

		if errors.Is(err, repositories.ErrProductAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{
				"error": "Product ID already exists",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create product",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Product created successfully",
		"product": product,
	})
}

// PUT /api/products/:id
func UpdateProduct(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid product ID",
		})
		return
	}

	var product models.ProductUpdate

	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid product data",
		})
		return
	}

	if err := services.UpdateProduct(id, &product); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update product",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Product updated successfully",
	})
}

// DELETE /api/products/:id
func DeleteProduct(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid product ID",
		})
		return
	}

	if err := services.DeleteProduct(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete product",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Product deleted successfully",
	})
}
