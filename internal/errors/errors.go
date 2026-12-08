package core_errors

import "errors"

var (
	ErrEmptyURL        = errors.New("url cannot be empty")
	ErrInvalidURL      = errors.New("invalid url format")
	ErrInvalidScheme   = errors.New("url must have http or https scheme")
	ErrEmptyCreatedAt  = errors.New("created_at cannot be zero")
	ErrInvalidExpire   = errors.New("expired_at must be after created_at")
	ErrEmptyUsername   = errors.New("username cannot be empty")
	ErrRedisNotFound   = errors.New("user not found in cache")
	ErrUserNotFound    = errors.New("user not found")
	ErrInvalidToken    = errors.New("invalid token")
	ErrExpiredToken    = errors.New("token expired")
	ErrRefreshNotFound = errors.New("refresh token not found")
	ErrForbidden       = errors.New("forbidden")
)
