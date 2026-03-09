package main

import (
	"context"
	"go-auth-service/internal/config"
	httpdelivery "go-auth-service/internal/delivery/http"
	"go-auth-service/internal/domain"
	"go-auth-service/internal/logger"
	"go-auth-service/internal/repository"
	"go-auth-service/internal/usecase"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// ========================================
	// 1. Initialize Zap Logger (harus paling awal)
	// ========================================
	logger.Init()
	defer logger.Sync() // flush buffer saat app shutdown

	// ========================================
	// 2. Load Config
	// ========================================
	cfg := config.LoadConfig()
	logger.Log.Info("Configuration loaded",
		zap.String("port", cfg.AppPort),
		zap.String("db_host", cfg.DBHost),
		zap.String("db_name", cfg.DBName),
	)

	// ========================================
	// 3. Connect Database
	// ========================================
	db, err := config.ConnectDB()
	if err != nil {
		logger.Log.Fatal("Failed to connect to database",
			zap.Error(err),
		)
	}
	logger.Log.Info("Database connected successfully")

	// ========================================
	// 4. Auto Migrate
	// ========================================
	if err := db.AutoMigrate(&domain.User{}); err != nil {
		logger.Log.Fatal("Failed to auto-migrate database",
			zap.Error(err),
		)
	}
	logger.Log.Info("Database migration completed")

	// ========================================
	// 5. Setup Gin Router
	// ========================================
	r := gin.Default()

	// Middleware: Request ID (UUID) + Request Logging (Zap)
	r.Use(httpdelivery.RequestIDMiddleware())
	r.Use(httpdelivery.RequestLoggerMiddleware())

	// ========================================
	// 6. Dependency Injection
	// ========================================
	userRepo := repository.NewUserRepository(db)
	authUseCase := usecase.NewAuthUseCase(userRepo, cfg.JWTSecret)

	httpdelivery.NewAuthHandler(r, authUseCase)

	// ========================================
	// 7. Protected Routes
	// ========================================
	protected := r.Group("/api")
	protected.Use(httpdelivery.JWTMiddleware(cfg.JWTSecret))
	{
		protected.GET("/profile", func(c *gin.Context) {
			userID, _ := c.Get("userID")
			requestID, _ := c.Get("request_id")

			logger.Log.Info("Profile accessed",
				zap.Any("user_id", userID),
				zap.Any("request_id", requestID),
			)

			c.JSON(200, gin.H{
				"message":    "Hello User",
				"userID":     userID,
				"request_id": requestID,
			})
		})
	}

	// ========================================
	// 8. Admin Routes
	// ========================================
	admin := r.Group("/admin")
	admin.Use(httpdelivery.JWTMiddleware(cfg.JWTSecret))
	admin.Use(httpdelivery.RoleMiddleware("admin"))
	{
		admin.GET("/dashboard", func(c *gin.Context) {
			requestID, _ := c.Get("request_id")

			logger.Log.Info("Admin dashboard accessed",
				zap.Any("request_id", requestID),
			)

			c.JSON(200, gin.H{
				"message":    "admin only",
				"request_id": requestID,
			})
		})
	}

	// ========================================
	// 9. Start Server with Graceful Shutdown
	// ========================================
	logger.Log.Info("Starting server",
		zap.String("port", cfg.AppPort),
	)

	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("Server failed to start",
				zap.Error(err),
			)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)

	<-quit
	logger.Log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Fatal("Server forced to shutdown",
			zap.Error(err),
		)
	}

	logger.Log.Info("Server exited gracefully")
}
