package usecase

import (
	"context"
	"fmt"
	"go-auth-service/internal/domain"
	"go-auth-service/internal/logger"
	"go-auth-service/internal/repository"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type AuthUseCase struct {
	userRepo  repository.UserRepository
	jwtSecret []byte
}

func NewAuthUseCase(userRepo repository.UserRepository, jwtSecret string) *AuthUseCase {
	return &AuthUseCase{
		userRepo:  userRepo,
		jwtSecret: []byte(jwtSecret),
	}
}

func (u *AuthUseCase) Register(ctx context.Context, email, password string) error {
	// cek apakah email sudah terdaftar
	existing, _ := u.userRepo.FindByEmail(ctx, email)
	if existing != nil {
		logger.Log.Warn("UseCase Register: email already exists",
			zap.String("email", email),
		)
		return domain.ErrEmailAlreadyUsed
	}

	// hash password
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		logger.Log.Error("UseCase Register: failed to hash password",
			zap.String("email", email),
			zap.Error(err),
		)
		return fmt.Errorf("failed to hash password: %w", err)
	}

	user := &domain.User{
		Email:    email,
		Password: string(hashedPassword),
		Role:     "user",
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		logger.Log.Error("UseCase Register: failed to create user in database",
			zap.String("email", email),
			zap.Error(err),
		)
		return fmt.Errorf("failed to create user: %w", err)
	}

	logger.Log.Info("UseCase Register: user created",
		zap.String("email", email),
		zap.Uint("user_id", user.ID),
	)

	return nil
}

func (u *AuthUseCase) Login(ctx context.Context, email, password string) (string, error) {
	user, err := u.userRepo.FindByEmail(ctx, email)
	if err != nil {
		logger.Log.Warn("UseCase Login: user not found",
			zap.String("email", email),
		)
		return "", domain.ErrInvalidEmailOrPassword
	}

	// compare password
	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	)

	if err != nil {
		logger.Log.Warn("UseCase Login: invalid password",
			zap.String("email", email),
		)
		return "", domain.ErrInvalidEmailOrPassword
	}

	// create token
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"role":    user.Role,
		"exp":     jwt.NewNumericDate(time.Now().Add(time.Minute * 15)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(u.jwtSecret)
	if err != nil {
		logger.Log.Error("UseCase Login: failed to sign JWT token",
			zap.String("email", email),
			zap.Error(err),
		)
		return "", err
	}

	logger.Log.Info("UseCase Login: token generated",
		zap.String("email", email),
		zap.Uint("user_id", user.ID),
		zap.String("role", user.Role),
	)

	return tokenString, nil
}
