package router

import (
	"goMod/controllers"
	"goMod/middleware"

	"github.com/go-chi/chi/v5"
)

type UserRouter struct {
	UserController *controllers.UserController
	AuthMiddleware *middleware.AuthMiddleware
}

func NewUserRouter(_userController *controllers.UserController, _authMiddleware *middleware.AuthMiddleware) Router {
	return &UserRouter{
		UserController: _userController,
		AuthMiddleware: _authMiddleware,
	}
}

func (ur *UserRouter) Register(r chi.Router) {
	r.With(middleware.LoginMiddleware).Post("/login", ur.UserController.LoginUser)
	r.With(middleware.CreateUserMiddleware).Post("/create", ur.UserController.CreateUser)
	r.Post("/refresh", ur.UserController.RefreshToken)
	r.Post("/logout", ur.UserController.LogoutUser)
	r.With(middleware.JWTMiddlewareAuth, ur.AuthMiddleware.RequiredAnyRoles("user", "admin")).Get("/profile", ur.UserController.GetUser)
}
