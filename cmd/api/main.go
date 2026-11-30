package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	_ "taskpulse/docs"
	"taskpulse/internal/handlers"
	"taskpulse/internal/logger"
	"taskpulse/internal/middleware"
	"time"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	dsn := os.Getenv("DATABASE_URL")

	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect DB:", err)
	}

	return db
}

// @title        TaskPulse API
// @version      1.0
// @description  Task management REST API
// @host         localhost:8080
// @basePath     /
func main() {
	_ = godotenv.Load()

	if len(os.Getenv("JWT_SECRET")) < 64 {
		log.Fatal("JWT_SECRET must be at least 64 characters; generate one with: openssl rand -hex 32")
	}

	log := logger.InitLogger()
	defer log.Sync()

	db := InitDB()
	h := handlers.Handler{DB: db, Logger: log}

	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	router.GET("/health", h.HealthCheck)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", middleware.RateLimitMiddleware(3), h.RegisterUser)
			auth.POST("/login", middleware.RateLimitMiddleware(5), h.LoginUser)
		}
		users := api.Group("/users")
		{
			users.GET("/me", middleware.AuthMiddleware(), h.GetMe)
		}
		clients := api.Group("/clients")
		{
			clients.GET("", middleware.AuthMiddleware(), h.GetClients)
			clients.POST("", middleware.AuthMiddleware(), h.CreateClient)
			clients.GET("/:id", middleware.AuthMiddleware(), h.GetClient)
			clients.PUT("/:id", middleware.AuthMiddleware(), h.UpdateClient)
			clients.DELETE("/:id", middleware.AuthMiddleware(), h.DeleteClient)
		}
		tasks := api.Group("/tasks")
		{
			tasks.GET("", middleware.AuthMiddleware(), h.GetTasks)
			tasks.POST("", middleware.AuthMiddleware(), h.CreateTask)
			tasks.GET("/:id", middleware.AuthMiddleware(), h.GetTask)
			tasks.PUT("/:id", middleware.AuthMiddleware(), h.UpdateTask)
			tasks.DELETE("/:id", middleware.AuthMiddleware(), h.DeleteTask)
		}
	}

	server := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, syscall.SIGINT, syscall.SIGTERM)
		<-sigint

		log.Info("shutdown signal received, gracefully stopping server...")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Error("server shutdown error", zap.Error(err))
		}
	}()

	log.Info("server starting on :8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal("server error", zap.Error(err))
	}

	log.Info("server stopped")
}
