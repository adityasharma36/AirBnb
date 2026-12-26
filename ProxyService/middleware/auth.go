package middleware

import (
	"context"
	"fmt"
	"net/http"
	"proxy/config"
	"proxy/utils/helper"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type ContextKey string

const (
	UserIDKey ContextKey = "userId"
	EmailKey  ContextKey = "email"
)

func StripIdentityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Del("X-User-Id")
		r.Header.Del("X-User-Email")
		next.ServeHTTP(w, r)
	})
}

func JWTMiddlewareAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var token string

		authHeader := r.Header.Get("Authorization")
		if authHeader != "" {
			if !strings.HasPrefix(authHeader, "Bearer ") {
				helper.WriteJsonErrResponse(w, http.StatusUnauthorized, "Authorization token must use Bearer scheme", nil)
				return
			}
			token = strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		} else if cookie, err := r.Cookie("access_token"); err == nil {
			token = strings.TrimSpace(cookie.Value)
		}

		if token == "" {
			helper.WriteJsonErrResponse(w, http.StatusUnauthorized, "Authorization token is required", nil)
			return
		}

		claims := jwt.MapClaims{}
		parsed, err := jwt.ParseWithClaims(token, &claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(config.GetString("JWT_SECRET", "mySecretKey")), nil
		})
		if err != nil || !parsed.Valid {
			helper.WriteJsonErrResponse(w, http.StatusUnauthorized, "Invalid or expired access token", err)
			return
		}

		userIdFloat, okId := claims["id"].(float64)
		email, okEmail := claims["email"].(string)
		tokenType, okType := claims["token_type"].(string)
		if !okId || !okEmail || !okType || tokenType != "access" {
			helper.WriteJsonErrResponse(w, http.StatusUnauthorized, "Invalid token claims", nil)
			return
		}

		userId := int64(userIdFloat)
		userIdStr := strconv.FormatInt(userId, 10)

		r.Header.Set("X-User-Id", userIdStr)
		r.Header.Set("X-User-Email", email)

		ctx := context.WithValue(r.Context(), UserIDKey, userId)
		ctx = context.WithValue(ctx, EmailKey, email)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
