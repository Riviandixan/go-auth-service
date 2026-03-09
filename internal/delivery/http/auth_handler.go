package http

import (
	"go-auth-service/internal/logger"
	"go-auth-service/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AuthHandler struct {
	authService *usecase.AuthUseCase
}

func NewAuthHandler(r *gin.Engine, authUseCase *usecase.AuthUseCase) {
	handler := &AuthHandler{authUseCase}

	r.POST("/register", handler.Register)
	r.POST("/login", handler.Login)
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	requestID, _ := c.Get("request_id")
	var req registerRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Log.Warn("Register: invalid request body",
			zap.Any("request_id", requestID),
			zap.Error(err),
		)
		c.JSON(http.StatusBadRequest, ApiResponse{
			Success: false,
			Message: "invalid request body",
			Error:   err.Error(),
		})
		return
	}

	logger.Log.Info("Register: attempt",
		zap.Any("request_id", requestID),
		zap.String("email", req.Email),
	)

	err := h.authService.Register(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		logger.Log.Warn("Register: failed",
			zap.Any("request_id", requestID),
			zap.String("email", req.Email),
			zap.Error(err),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	logger.Log.Info("Register: success",
		zap.Any("request_id", requestID),
		zap.String("email", req.Email),
	)

	c.JSON(http.StatusOK, ApiResponse{
		Success: true,
		Message: "user registered",
	})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	requestID, _ := c.Get("request_id")
	var req loginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Log.Warn("Login: invalid request body",
			zap.Any("request_id", requestID),
			zap.Error(err),
		)
		c.JSON(http.StatusBadRequest, ApiResponse{
			Success: false,
			Message: "invalid request body",
			Error:   err.Error(),
		})
		return
	}

	logger.Log.Info("Login: attempt",
		zap.Any("request_id", requestID),
		zap.String("email", req.Email),
	)

	token, err := h.authService.Login(
		c.Request.Context(),
		req.Email,
		req.Password,
	)

	if err != nil {
		logger.Log.Warn("Login: failed",
			zap.Any("request_id", requestID),
			zap.String("email", req.Email),
			zap.Error(err),
		)
		c.JSON(http.StatusUnauthorized, ApiResponse{
			Success: false,
			Message: "invalid email or password",
			Error:   err.Error(),
		})
		return
	}

	logger.Log.Info("Login: success",
		zap.Any("request_id", requestID),
		zap.String("email", req.Email),
	)

	c.JSON(http.StatusOK, ApiResponse{
		Success: true,
		Message: "login successful",
		Data: gin.H{
			"access_token": token,
		},
	})
}
