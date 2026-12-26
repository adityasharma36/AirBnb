package controllers

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"goMod/config"
	"goMod/dto"
	"goMod/service"
	"goMod/utils/helper"
)

type UserController struct {
	UserService service.UserService
}

func NewUserController(userService service.UserService) *UserController {
	return &UserController{
		UserService: userService,
	}
}

func setAuthCookies(w http.ResponseWriter, tokens *dto.AuthTokensResponseDTO) {
	isSecure := config.GetString("APP_ENV", "development") == "production"

	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    tokens.AccessToken,
		Path:     "/",
		Expires:  time.Now().Add(helper.GetAccessTokenTTL()),
		HttpOnly: true,
		Secure:   isSecure,
		SameSite: http.SameSiteLaxMode,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    tokens.RefreshToken,
		Path:     "/",
		Expires:  time.Now().Add(helper.GetRefreshTokenTTL()),
		HttpOnly: true,
		Secure:   isSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearAuthCookies(w http.ResponseWriter) {
	isSecure := config.GetString("APP_ENV", "development") == "production"

	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   isSecure,
		SameSite: http.SameSiteLaxMode,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   isSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func extractRefreshToken(r *http.Request) string {
	var payload dto.RefreshTokenRequestDTO
	if r.Body != nil {
		if err := helper.ReadJsonBody(r, &payload); err != nil && !errors.Is(err, io.EOF) {
			return ""
		}
		if payload.RefreshToken != "" {
			return payload.RefreshToken
		}
	}

	if cookie, err := r.Cookie("refresh_token"); err == nil && cookie.Value != "" {
		return cookie.Value
	}

	return ""
}

func (u *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
	value := r.Context().Value(dto.UserCreateKey)
	user, ok := value.(*dto.CreateUserRequestDTO)
	if !ok || user == nil {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid user request", nil)
		return
	}

	created, err := u.UserService.CreateUser(
		user.Username,
		user.Email,
		user.Password,
	)
	if err != nil {
		if errors.Is(err, service.ErrUserAlreadyExists) {
			helper.WriteJsonErrResponse(w, http.StatusConflict, "Email or username already exists", err)
			return
		}
		if errors.Is(err, service.ErrDefaultRoleNotFound) {
			helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Default user role is not configured; run database migrations", err)
			return
		}

		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to create user", err)
		return
	}

	helper.WriteJsonSucResp(w, http.StatusCreated, "User created successfully", created)
}

func (u *UserController) LoginUser(w http.ResponseWriter, r *http.Request) {
	value := r.Context().Value(dto.PayloadKey)
	payload, ok := value.(*dto.LoginUserRequestDTO)
	if !ok || payload == nil {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid login request", nil)
		return
	}

	tokens, err := u.UserService.LoginUser(payload)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			helper.WriteJsonErrResponse(w, http.StatusUnauthorized, "Invalid email or password", err)
			return
		}
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to login user", err)
		return
	}

	setAuthCookies(w, tokens)

	helper.WriteJsonSucResp(w, http.StatusOK, "Login successful", tokens)
}

func (u *UserController) RefreshToken(w http.ResponseWriter, r *http.Request) {
	refreshToken := extractRefreshToken(r)
	if refreshToken == "" {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Refresh token is required", nil)
		return
	}

	tokens, err := u.UserService.RefreshToken(refreshToken)
	if err != nil {
		if errors.Is(err, service.ErrInvalidRefreshToken) {
			helper.WriteJsonErrResponse(w, http.StatusUnauthorized, "Invalid or expired refresh token", err)
			return
		}
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to refresh token", err)
		return
	}

	setAuthCookies(w, tokens)

	helper.WriteJsonSucResp(w, http.StatusOK, "Token refreshed successfully", tokens)
}

func (u *UserController) LogoutUser(w http.ResponseWriter, r *http.Request) {
	refreshToken := extractRefreshToken(r)
	if refreshToken == "" {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Refresh token is required", nil)
		return
	}

	if err := u.UserService.LogoutUser(refreshToken); err != nil {
		if errors.Is(err, service.ErrInvalidRefreshToken) {
			clearAuthCookies(w)
			helper.WriteJsonErrResponse(w, http.StatusUnauthorized, "Invalid or already revoked refresh token", err)
			return
		}
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to logout user", err)
		return
	}

	clearAuthCookies(w)
	helper.WriteJsonSucResp(w, http.StatusOK, "Logout successful", nil)
}

func (u *UserController) GetUser(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Fetching user by ID in UserController")

	userId := r.URL.Query().Get("id")
	if userId == "" {
		if ctxUserId, ok := r.Context().Value("userID").(string); ok {
			userId = ctxUserId
		}
	}

	fmt.Println("User ID from context or query:", userId)

	if userId == "" {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "User ID is required", fmt.Errorf("missing user ID"))
		return
	}

	user, err := u.UserService.GetUser(userId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			helper.WriteJsonErrResponse(w, http.StatusNotFound, "User not found", fmt.Errorf("user with ID %s not found", userId))
			return
		}
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to fetch user", err)
		return
	}
	if user == nil {
		helper.WriteJsonErrResponse(w, http.StatusNotFound, "User not found", fmt.Errorf("user with ID %s not found", userId))
		return
	}

	helper.WriteJsonSucResp(w, http.StatusOK, "User fetched successfully", user)
	fmt.Println("User fetched successfully:", user)
}
