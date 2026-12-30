package router

import (
	"goMod/controllers"
	"goMod/middleware"

	"github.com/go-chi/chi/v5"
)

type RoleRouter struct {
	roleController *controllers.RoleController
	authMiddleware *middleware.AuthMiddleware
}

func NewRoleRouter(_roleController *controllers.RoleController, _authMiddleware *middleware.AuthMiddleware) Router {
	return &RoleRouter{
		roleController: _roleController,
		authMiddleware: _authMiddleware,
	}
}

func (rr *RoleRouter) Register(r chi.Router) {
	r.Get("/roles/{id}", rr.roleController.GetRoleById)
	r.Get("/roles", rr.roleController.GetAllRoles)
	r.With(middleware.CreateRoleRequestValidator).Post("/roles", rr.roleController.CreateRole)
	r.With(middleware.UpdateRoleRequestValidator).Put("/roles/{id}", rr.roleController.UpdateRole)
	r.Delete("/roles/{id}", rr.roleController.DeleteRole)

	// Role permissions operations
	r.Get("/roles/{id}/permissions", rr.roleController.GetRolePermissions)
	r.With(middleware.AssignPermissionRequestValidator).Post("/roles/{id}/permissions", rr.roleController.AssignPermissionToRole)
	r.With(middleware.RemovePermissionRequestValidator).Delete("/roles/{id}/permissions", rr.roleController.RemovePermissionFromRole)
	r.Get("/role-permissions", rr.roleController.GetAllRolePermissions)
	r.With(middleware.JWTMiddlewareAuth).Get("/me/roles", rr.roleController.GetMyRoles)
	r.With(middleware.JWTMiddlewareAuth, rr.authMiddleware.RequireAllRoles("admin")).Post("/roles/{userId}/assign/{roleId}", rr.roleController.AssignRoleToUser)
}
