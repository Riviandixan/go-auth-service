package domain

import "errors"

var (
	ErrInvalidCredentials     = errors.New("invalid credentials")
	ErrUserNotFound           = errors.New("user not found")
	ErrEmailAlreadyUsed       = errors.New("email already used")
	ErrInternal               = errors.New("internal error")
	ErrInvalidEmailOrPassword = errors.New("invalid email or password")
)
