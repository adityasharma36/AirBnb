package middleware

import (
	"context"
	"fmt"
	repo "goMod/db/repositories"
	"goMod/utils/helper"
	"net/http"
	"strconv"
	"strings"
)

type ContextKey string

const (
	UserIDKey ContextKey = "userId"
	EmailKey  ContextKey = "email"
)

type AuthMiddleware struct {
	userRoleRepository repo.UserRoleRepository
}

func NewAuthMiddleware(userRoleRepo repo.UserRoleRepository) *AuthMiddleware {
	return &AuthMiddleware{
		userRoleRepository: userRoleRepo,
	}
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

		claims, err := helper.ParseAndValidateToken(token, helper.TokenTypeAccess)
		if err != nil {
			helper.WriteJsonErrResponse(w, http.StatusUnauthorized, "Invalid or expired access token", err)
			return
		}

		userIdStr := strconv.FormatInt(claims.UserId, 10)
		fmt.Println("Authenticated user ID:", claims.UserId, "Email:", claims.Email)

		ctx := context.WithValue(r.Context(), "userID", userIdStr)
		ctx = context.WithValue(ctx, "email", claims.Email)
		ctx = context.WithValue(ctx, UserIDKey, claims.UserId)
		ctx = context.WithValue(ctx, EmailKey, claims.Email)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (am *AuthMiddleware) RequireAllRoles(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userIdStr, ok := r.Context().Value("userID").(string)
			if !ok || userIdStr == "" {
				helper.WriteJsonErrResponse(w, http.StatusUnauthorized, "Unauthorized: missing user context", nil)
				return
			}

			userId, err := strconv.ParseInt(userIdStr, 10, 64)
			if err != nil {
				helper.WriteJsonErrResponse(w, http.StatusUnauthorized, "Invalid user ID", err)
				return
			}

			hasAllRoles, err := am.userRoleRepository.HasAllRoles(userId, roles)
			if err != nil {
				helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Error checking user roles", err)
				return
			}

			if !hasAllRoles {
				helper.WriteJsonErrResponse(w, http.StatusForbidden, "Forbidden: You do not have the required roles", nil)
				return
			}

			fmt.Println("User has all required roles:", roles)
			next.ServeHTTP(w, r)
		})
	}
}

func (am *AuthMiddleware) RequiredAnyRoles(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userIdStr, ok := r.Context().Value("userID").(string)
			if !ok || userIdStr == "" {
				helper.WriteJsonErrResponse(w, http.StatusUnauthorized, "Unauthorized: missing user context", nil)
				return
			}

			userId, err := strconv.ParseInt(userIdStr, 10, 64)
			if err != nil {
				helper.WriteJsonErrResponse(w, http.StatusUnauthorized, "Invalid user ID", err)
				return
			}

			hasAnyRole, err := am.userRoleRepository.HasAnyRoles(userId, roles)
			if err != nil {
				helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Error checking user roles", err)
				return
			}

			if !hasAnyRole {
				helper.WriteJsonErrResponse(w, http.StatusForbidden, "Forbidden: You do not have any of the required roles", nil)
				return
			}

			fmt.Println("User has at least one required role from:", roles)
			next.ServeHTTP(w, r)
		})
	}
}
