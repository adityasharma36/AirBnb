package helper

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"goMod/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

var (
	ErrInvalidToken     = errors.New("invalid token")
	ErrInvalidTokenType = errors.New("invalid token type")
)

type TokenClaims struct {
	UserId    int64
	Email     string
	TokenType string
	ExpiresAt time.Time
}

func getJWTSecret() []byte {
	return []byte(config.GetString("JWT_SECRET", "mySecretKey"))
}

func GetAccessTokenTTL() time.Duration {
	minutes := config.GetInt("ACCESS_TOKEN_EXPIRY_MINUTES", 15)
	if minutes <= 0 {
		minutes = 15
	}
	return time.Duration(minutes) * time.Minute
}

func GetRefreshTokenTTL() time.Duration {
	days := config.GetInt("REFRESH_TOKEN_EXPIRY_DAYS", 7)
	if days <= 0 {
		days = 7
	}
	return time.Duration(days) * 24 * time.Hour
}

func GenerateToken(userId int64, email string, tokenType string, ttl time.Duration) (string, time.Time, error) {
	now := time.Now().UTC()
	expiresAt := now.Add(ttl)

	jtiBytes := make([]byte, 16)
	if _, err := rand.Read(jtiBytes); err != nil {
		return "", time.Time{}, fmt.Errorf("generate token id: %w", err)
	}

	claims := jwt.MapClaims{
		"id":         userId,
		"email":      email,
		"token_type": tokenType,
		"jti":        hex.EncodeToString(jtiBytes),
		"iat":        now.Unix(),
		"exp":        expiresAt.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(getJWTSecret())
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign %s token: %w", tokenType, err)
	}

	return signed, expiresAt, nil
}

func ParseAndValidateToken(tokenString string, expectedType string) (*TokenClaims, error) {
	claims := jwt.MapClaims{}

	parsed, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return getJWTSecret(), nil
	})
	if err != nil || !parsed.Valid {
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
		}
		return nil, ErrInvalidToken
	}

	userIdFloat, okId := claims["id"].(float64)
	email, okEmail := claims["email"].(string)
	tokenType, okType := claims["token_type"].(string)
	if !okId || !okEmail || !okType {
		return nil, ErrInvalidToken
	}

	if expectedType != "" && tokenType != expectedType {
		return nil, ErrInvalidTokenType
	}

	var expiresAt time.Time
	if expFloat, ok := claims["exp"].(float64); ok {
		expiresAt = time.Unix(int64(expFloat), 0).UTC()
	}

	return &TokenClaims{
		UserId:    int64(userIdFloat),
		Email:     email,
		TokenType: tokenType,
		ExpiresAt: expiresAt,
	}, nil
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
