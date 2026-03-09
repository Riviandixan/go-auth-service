package http

import (
	"net/http"
	"strings"
	"time"

	"go-auth-service/internal/logger"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// RequestIDMiddleware generates a unique UUID v4 for each incoming request.
// The request_id is:
// - Stored in the Gin context (c.Get("request_id"))
// - Set as X-Request-ID response header
//
// This enables end-to-end request tracing across all layers.
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := uuid.New().String()
		c.Set("request_id", requestID)
		c.Writer.Header().Set("X-Request-ID", requestID)
		c.Next()
	}
}

// RequestLoggerMiddleware logs every HTTP request using Zap structured logging.
// It captures: method, path, status, latency, client IP, and request_id (from UUID middleware).
//
// This middleware should be placed AFTER RequestIDMiddleware in the chain
// so that the request_id is available.
func RequestLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Process the request
		c.Next()

		// After request is processed
		latency := time.Since(start)
		statusCode := c.Writer.Status()
		requestID, _ := c.Get("request_id")

		// Build structured log fields
		fields := []zap.Field{
			zap.String("request_id", requestID.(string)),
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", statusCode),
			zap.Duration("latency", latency),
			zap.String("client_ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
		}

		// Log with appropriate level based on status code
		switch {
		case statusCode >= 500:
			logger.Log.Error("Server error", fields...)
		case statusCode >= 400:
			logger.Log.Warn("Client error", fields...)
		default:
			logger.Log.Info("Request completed", fields...)
		}
	}
}

// JWTMiddleware validates the JWT token from the Authorization header.
// On success, it sets user_id and role in the Gin context.
func JWTMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID, _ := c.Get("request_id")

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			logger.Log.Warn("Missing authorization token",
				zap.Any("request_id", requestID),
				zap.String("path", c.Request.URL.Path),
			)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			logger.Log.Warn("Invalid JWT token",
				zap.Any("request_id", requestID),
				zap.String("path", c.Request.URL.Path),
				zap.Error(err),
			)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		claims := token.Claims.(jwt.MapClaims)

		c.Set("user_id", claims["user_id"])
		c.Set("role", claims["role"])

		logger.Log.Debug("JWT token validated",
			zap.Any("request_id", requestID),
			zap.Any("user_id", claims["user_id"]),
			zap.Any("role", claims["role"]),
		)

		c.Next()
	}
}

// RoleMiddleware checks if the authenticated user has the required role.
func RoleMiddleware(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID, _ := c.Get("request_id")

		roleVal, exists := c.Get("role")
		if !exists {
			logger.Log.Warn("Role not found in context",
				zap.Any("request_id", requestID),
				zap.String("path", c.Request.URL.Path),
			)
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			c.Abort()
			return
		}

		role := roleVal.(string)

		if role != requiredRole {
			logger.Log.Warn("Insufficient role",
				zap.Any("request_id", requestID),
				zap.String("required_role", requiredRole),
				zap.String("actual_role", role),
			)
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			c.Abort()
			return
		}

		c.Next()
	}
}
