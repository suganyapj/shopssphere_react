package main

import (
	"log"
	"net/http"

	"shopsphere_backend/config"
	"shopsphere_backend/controllers"
	"shopsphere_backend/seed"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	if err := seed.SeedProducts(); err != nil {
		log.Fatal("Product seeding failed:", err)
	}

	r := gin.Default()
r.Use(cors.New(cors.Config{
    AllowOrigins: []string{"http://localhost:5173"},
    AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
    AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
}))
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "ShopSphere API is running",
		})
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})

r.GET("/api/products", controllers.GetAllProducts)
r.GET("/api/products/:id", controllers.GetProductByID)
r.POST("/api/products", controllers.CreateProduct)
r.PUT("/api/products/:id", controllers.UpdateProduct)
r.DELETE("/api/products/:id", controllers.DeleteProduct)
	r.Run(":8080")
}
