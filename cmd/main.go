package main

import (
	"log"
	"os"

	"github.com/Bimos6/subscription-service/internal/handler"
	"github.com/Bimos6/subscription-service/internal/model"
	"github.com/Bimos6/subscription-service/internal/repository"
	"github.com/Bimos6/subscription-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	dsn := "host=" + os.Getenv("DB_HOST") +
		" user=" + os.Getenv("DB_USER") +
		" password=" + os.Getenv("DB_PASSWORD") +
		" dbname=" + os.Getenv("DB_NAME") +
		" port=" + os.Getenv("DB_PORT") +
		" sslmode=disable TimeZone=UTC"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := db.AutoMigrate(&model.Subscription{}); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Connected to database successfully")

	subscriptionRepo := repository.NewSubscriptionRepository(db)
	subscriptionService := service.NewSubscriptionService(subscriptionRepo)
	subscriptionHandler := handler.NewSubscriptionHandler(subscriptionService)

	router := gin.Default()

	router.SetTrustedProxies([]string{"127.0.0.1"})

    router.Static("/swagger", "./swagger")

	api := router.Group("/api")
	{
		subscriptions := api.Group("/subscriptions")
		{
			subscriptions.POST("/", subscriptionHandler.CreateSubscription)
			subscriptions.GET("/", subscriptionHandler.ListSubscriptions)
			subscriptions.GET("/total-cost", subscriptionHandler.GetTotalCost)
			subscriptions.GET("/:id", subscriptionHandler.GetSubscription)
			subscriptions.PUT("/:id", subscriptionHandler.UpdateSubscription)
			subscriptions.DELETE("/:id", subscriptionHandler.DeleteSubscription)
		}
	}

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
