package service

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	db "goMod/db/repositories"
	"goMod/dto"
	"goMod/model"
	"goMod/utils/helper"
)

const DefaultUserRole = "user"

var (
	ErrUserAlreadyExists   = db.ErrUserAlreadyExists
	ErrDefaultRoleNotFound = db.ErrDefaultRoleNotFound
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
)

type UserService interface {
	GetUser(id string) (*model.User, error)
	CreateUser(username, email, password string) (*model.User, error)
	LoginUser(payload *dto.LoginUserRequestDTO) (*dto.AuthTokensResponseDTO, error)
	RefreshToken(refreshToken string) (*dto.AuthTokensResponseDTO, error)
	LogoutUser(refreshToken string) error
}

type UserServiceImpl struct {
	userRepository  db.UserRepository
	tokenRepository db.TokenRepository
}

func NewUserService(
	userRepository db.UserRepository,
	tokenRepository db.TokenRepository,
) UserService {
	return &UserServiceImpl{
		userRepository:  userRepository,
		tokenRepository: tokenRepository,
	}
}

func (u *UserServiceImpl) GetUser(id string) (*model.User, error) {
	user, err := u.userRepository.GetUserById(id)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *UserServiceImpl) CreateUser(
	username string,
	email string,
	password string,
) (*model.User, error) {
	hashedPassword, err := helper.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user, err := u.userRepository.CreateWithDefaultRole(
		username,
		email,
		hashedPassword,
		DefaultUserRole,
	)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *UserServiceImpl) LoginUser(
	payload *dto.LoginUserRequestDTO,
) (*dto.AuthTokensResponseDTO, error) {
	user, err := u.userRepository.GetUserByEmail(payload.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if !helper.CheckPasswordHash(payload.Password, user.Password) {
		return nil, ErrInvalidCredentials
	}

	accessToken, _, err := helper.GenerateToken(
		user.Id,
		user.Email,
		helper.TokenTypeAccess,
		helper.GetAccessTokenTTL(),
	)
	if err != nil {
		return nil, fmt.Errorf("create access token: %w", err)
	}

	refreshToken, refreshExpiresAt, err := helper.GenerateToken(
		user.Id,
		user.Email,
		helper.TokenTypeRefresh,
		helper.GetRefreshTokenTTL(),
	)
	if err != nil {
		return nil, fmt.Errorf("create refresh token: %w", err)
	}

	refreshTokenHash := helper.HashToken(refreshToken)
	if _, err := u.tokenRepository.SaveToken(user.Id, refreshTokenHash, refreshExpiresAt); err != nil {
		return nil, fmt.Errorf("store refresh token: %w", err)
	}

	return &dto.AuthTokensResponseDTO{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (u *UserServiceImpl) RefreshToken(
	refreshToken string,
) (*dto.AuthTokensResponseDTO, error) {
	claims, err := helper.ParseAndValidateToken(refreshToken, helper.TokenTypeRefresh)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}

	oldTokenHash := helper.HashToken(refreshToken)
	storedToken, err := u.tokenRepository.GetByTokenHash(oldTokenHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvalidRefreshToken
		}
		return nil, fmt.Errorf("lookup refresh token: %w", err)
	}

	if storedToken.Revoked || storedToken.UserId != claims.UserId || storedToken.ExpiresAt.Before(time.Now().UTC()) {
		return nil, ErrInvalidRefreshToken
	}

	newAccessToken, _, err := helper.GenerateToken(
		claims.UserId,
		claims.Email,
		helper.TokenTypeAccess,
		helper.GetAccessTokenTTL(),
	)
	if err != nil {
		return nil, fmt.Errorf("create access token: %w", err)
	}

	newRefreshToken, newRefreshExpiresAt, err := helper.GenerateToken(
		claims.UserId,
		claims.Email,
		helper.TokenTypeRefresh,
		helper.GetRefreshTokenTTL(),
	)
	if err != nil {
		return nil, fmt.Errorf("create refresh token: %w", err)
	}

	newRefreshTokenHash := helper.HashToken(newRefreshToken)
	if _, err := u.tokenRepository.RotateToken(
		oldTokenHash,
		claims.UserId,
		newRefreshTokenHash,
		newRefreshExpiresAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvalidRefreshToken
		}
		return nil, fmt.Errorf("rotate refresh token: %w", err)
	}

	return &dto.AuthTokensResponseDTO{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

func (u *UserServiceImpl) LogoutUser(refreshToken string) error {
	if refreshToken == "" {
		return ErrInvalidRefreshToken
	}

	tokenHash := helper.HashToken(refreshToken)
	err := u.tokenRepository.RevokeToken(tokenHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrInvalidRefreshToken
		}
		return fmt.Errorf("revoke refresh token: %w", err)
	}

	return nil
}
