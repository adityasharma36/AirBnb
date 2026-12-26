package dto

import "goMod/config"

type payloadKey string
type userCreateKey string


var PayloadKey payloadKey = payloadKey(config.GetString("PayloadKey", "loginPayload"))
var UserCreateKey userCreateKey = userCreateKey(config.GetString("UserCreateKey", "createUserPayload"))

type LoginUserRequestDTO struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type CreateUserRequestDTO struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Username string `json:"username" validate:"required"`
}

type RefreshTokenRequestDTO struct {
	RefreshToken string `json:"refresh_token"`
}

type AuthTokensResponseDTO struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}
