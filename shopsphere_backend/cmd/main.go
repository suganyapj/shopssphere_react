package main

import (
	"log"
	"os"
	"net/http"
	"shopsphere_backend/config"
	"shopsphere_backend/controllers"
	"shopsphere_backend/middleware"
	models "shopsphere_backend/models"
	"shopsphere_backend/seed"
	"shopsphere_backend/services"
	"github.com/joho/godotenv"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	godotenv.Load()
	if err := godotenv.Load(); err != nil {
    log.Println("Warning: .env file not found")
}
	config.ConnectDB()
	services.InitRazorpay()
	err := config.DB.AutoMigrate(&models.User{}, &models.Order{},
		&models.OrderItem{}, &models.CartItem{}, &models.WishlistItem{}, &models.Product{}, &models.Payment{}, &models.WebhookEvent{}, &models.Invoice{},    &models.PasswordResetToken{},
	)

	if err != nil {
		log.Fatal("Database migration failed:", err)
	}

	log.Println("Database tables migration completed successfully!")
	if err := seed.SeedProducts(); err != nil {
		log.Fatal("Product seeding failed:", err)
	}

	r := gin.Default()
	frontendURL := os.Getenv("FRONTEND_URL")
if frontendURL == "" {
    frontendURL = "http://localhost:5173"
}

r.Use(cors.New(cors.Config{
    AllowOrigins: []string{frontendURL},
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
	// r.POST("/api/products", controllers.CreateProduct)
	// r.PUT("/api/products/:id", controllers.UpdateProduct)
	// r.DELETE("/api/products/:id", controllers.DeleteProduct)

	r.POST("/api/products",
    middleware.AuthMiddleware(),
    middleware.RequireRole("admin"),
    controllers.CreateProduct,
)

r.PUT("/api/products/:id",
    middleware.AuthMiddleware(),
    middleware.RequireRole("admin"),
    controllers.UpdateProduct,
)

r.DELETE("/api/products/:id",
    middleware.AuthMiddleware(),
    middleware.RequireRole("admin"),
    controllers.DeleteProduct,
)
	r.POST("/api/register", controllers.RegisterUser)
	r.POST("/api/reset-password", controllers.ResetPassword)
	r.POST("/api/login", controllers.LoginUser)
	r.POST("/api/forgot-password", controllers.ForgotPassword)
	r.GET("/api/profile", middleware.AuthMiddleware(), func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		email, _ := c.Get("email")
		role, _ := c.Get("role")

		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome! You are authenticated.",
			"user_id": userID,
			"email":   email,
			"role":    role,
		})
	})

	// Admin-only route
	r.GET("/api/admin/dashboard",
		middleware.AuthMiddleware(),
		middleware.RequireRole("admin"),
		func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Welcome to Admin Dashboard",
				"role":    c.GetString("role"),
			})
		},
	)

	// Customer order routes
	r.POST(
		"/api/orders",
		middleware.AuthMiddleware(),
		controllers.CreateOrder,
	)

	r.GET(
		"/api/orders",
		middleware.AuthMiddleware(),
		controllers.GetMyOrders,
	)

	r.GET(
		"/api/orders/:id",
		middleware.AuthMiddleware(),
		controllers.GetOrderByID,
	)

	// Admin order status route
	// Admin: Get all customer orders
	r.GET(
		"/api/admin/orders",
		middleware.AuthMiddleware(),
		middleware.RequireRole("admin"),
		controllers.GetAllOrders,
	)
	r.PUT(
		"/api/admin/orders/:id/status",
		middleware.AuthMiddleware(),
		middleware.RequireRole("admin"),
		controllers.UpdateOrderStatus,
	)
	r.POST(
		"/api/admin/orders/:id/collect-cod",
		middleware.AuthMiddleware(),
		middleware.RequireRole("admin"),
		controllers.CollectCODPayment,
	)
	// Customer Cart Routes
	r.POST(
		"/api/cart",
		middleware.AuthMiddleware(),
		controllers.AddToCart,
	)

	r.GET(
		"/api/cart",
		middleware.AuthMiddleware(),
		controllers.GetCart,
	)

	r.PUT(
		"/api/cart/:id",
		middleware.AuthMiddleware(),
		controllers.UpdateCartItem,
	)

	r.DELETE(
		"/api/cart/:id",
		middleware.AuthMiddleware(),
		controllers.RemoveCartItem,
	)

	r.DELETE(
		"/api/cart",
		middleware.AuthMiddleware(),
		controllers.ClearCart,
	)
	// Customer Wishlist Routes
	r.POST("/api/wishlist", middleware.AuthMiddleware(), controllers.AddToWishlist)

	r.GET("/api/wishlist", middleware.AuthMiddleware(), controllers.GetWishlist)

	r.DELETE("/api/wishlist/:id", middleware.AuthMiddleware(), controllers.RemoveWishlistItem)

	r.DELETE("/api/wishlist", middleware.AuthMiddleware(), controllers.ClearWishlist)

	// Payment routes
	r.POST("/api/payments/create-order", middleware.AuthMiddleware(), controllers.CreatePayment)
	r.POST(
		"/api/payments/verify",
		middleware.AuthMiddleware(),
		controllers.VerifyPayment,
	)
	r.GET("/api/payments/:id", middleware.AuthMiddleware(), controllers.GetPaymentByOrderID)
	// Razorpay Webhook (No JWT authentication)
	r.POST("/api/payments/webhook", controllers.RazorpayWebhook)
	r.GET("/api/invoices/:orderId", middleware.AuthMiddleware(), controllers.GetInvoice)
	r.GET(
		"/api/invoices/:orderId/pdf",
		middleware.AuthMiddleware(),
		controllers.DownloadInvoicePDF,
	)
	r.PUT(
    "/api/orders/:id/cancel",
    middleware.AuthMiddleware(),
    controllers.CancelMyOrder,
)
port := os.Getenv("PORT")
if port == "" {
    port = "8080"
}

if err := r.Run(":" + port); err != nil {
    log.Fatal("Server failed to start:", err)
}
}
