package auth_service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	core_errors "url_shorter/internal/errors"

	"github.com/golang-jwt/jwt/v5"
)

const (
	accessTokenType  = "access"
	refreshTokenType = "refresh"
	tokenIssuer      = "url-shorter"
)

type tokenClaims struct {
	TokenType string `json:"typ"`
	jwt.RegisteredClaims
}

type TokenManager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewTokenManager(secret string, accessTTL, refreshTTL time.Duration) *TokenManager {
	return &TokenManager{
		secret:     []byte(secret),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

func (m *TokenManager) AccessTTL() time.Duration {
	return m.accessTTL
}

func (m *TokenManager) RefreshTTL() time.Duration {
	return m.refreshTTL
}

func (m *TokenManager) GenerateAccess(userID int) (string, error) {
	jti, err := newJTI()
	if err != nil {
		return "", err
	}

	return m.generate(userID, accessTokenType, jti, m.accessTTL)
}

func (m *TokenManager) GenerateRefresh(userID int) (string, string, error) {
	jti, err := newJTI()
	if err != nil {
		return "", "", err
	}

	token, err := m.generate(userID, refreshTokenType, jti, m.refreshTTL)
	if err != nil {
		return "", "", err
	}

	return token, jti, nil
}

func (m *TokenManager) ParseAccess(token string) (int, error) {
	claims, err := m.parse(token, accessTokenType)
	if err != nil {
		return 0, err
	}

	return subjectID(claims.Subject)
}

func (m *TokenManager) ParseRefresh(token string) (int, string, error) {
	claims, err := m.parse(token, refreshTokenType)
	if err != nil {
		return 0, "", err
	}

	userID, err := subjectID(claims.Subject)
	if err != nil {
		return 0, "", err
	}
	if claims.ID == "" {
		return 0, "", core_errors.ErrInvalidToken
	}

	return userID, claims.ID, nil
}

func (m *TokenManager) generate(userID int, tokenType, jti string, ttl time.Duration) (string, error) {
	now := time.Now()

	claims := tokenClaims{
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.Itoa(userID),
			Issuer:    tokenIssuer,
			ID:        jti,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}

	return signed, nil
}

func (m *TokenManager) parse(tokenString, tokenType string) (*tokenClaims, error) {
	claims := &tokenClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, core_errors.ErrInvalidToken
			}
			return m.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuer(tokenIssuer),
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, core_errors.ErrExpiredToken
		}
		return nil, fmt.Errorf("%w: %v", core_errors.ErrInvalidToken, err)
	}
	if !token.Valid {
		return nil, core_errors.ErrInvalidToken
	}
	if claims.TokenType != tokenType {
		return nil, core_errors.ErrInvalidToken
	}

	return claims, nil
}

func subjectID(subject string) (int, error) {
	id, err := strconv.Atoi(subject)
	if err != nil || id <= 0 {
		return 0, core_errors.ErrInvalidToken
	}

	return id, nil
}

func newJTI() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate token id: %w", err)
	}

	return hex.EncodeToString(buf), nil
}
