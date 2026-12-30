package controllers

import (
	"database/sql"
	"errors"
	"fmt"
	db "goMod/db/repositories"
	"goMod/dto"
	"goMod/service"
	"goMod/utils/helper"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type RoleController struct {
	RoleService service.RoleService
}

func NewRoleController(roleService service.RoleService) *RoleController {
	return &RoleController{
		RoleService: roleService,
	}
}

func (rc *RoleController) AssignRoleToUser(w http.ResponseWriter, r *http.Request) {
	userId := chi.URLParam(r, "userId")
	roleId := chi.URLParam(r, "roleId")
	if userId == "" {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "User ID is required", fmt.Errorf("missing user ID"))
		return
	}
	if roleId == "" {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Role ID is required", fmt.Errorf("missing role ID"))
		return
	}

	roleIdInt, err := strconv.ParseInt(roleId, 10, 64)
	if err != nil {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid role ID", err)
		return
	}

	userIdInt, err := strconv.ParseInt(userId, 10, 64)
	if err != nil {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	err = rc.RoleService.AssignRoleToUser(userIdInt, roleIdInt)
	if err != nil {
		if errors.Is(err, db.ErrRoleAlreadyAssigned) {
			helper.WriteJsonErrResponse(w, http.StatusConflict, "Role is already assigned to user", err)
			return
		}
		if errors.Is(err, db.ErrReferenceNotFound) {
			helper.WriteJsonErrResponse(w, http.StatusNotFound, "User or role not found", err)
			return
		}
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to assign role to user", err)
		return
	}

	helper.WriteJsonSucResp(w, http.StatusOK, "Role assigned to user successfully", nil)
}

func (rc *RoleController) GetRoleById(w http.ResponseWriter, r *http.Request) {
	roleId := chi.URLParam(r, "id")
	if roleId == "" {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Role ID is required", fmt.Errorf("missing role ID"))
		return
	}
	id, err := strconv.ParseInt(roleId, 10, 64)
	if err != nil {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid role ID", err)
		return
	}
	role, err := rc.RoleService.GetRoleById(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			helper.WriteJsonErrResponse(w, http.StatusNotFound, "Role not found", fmt.Errorf("role with ID %s not found", roleId))
			return
		}
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to fetch role", err)
		return
	}

	if role == nil {
		helper.WriteJsonErrResponse(w, http.StatusNotFound, "Role not found", fmt.Errorf("role with ID %s not found", roleId))
		return
	}

	helper.WriteJsonSucResp(w, http.StatusOK, "Role fetched successfully", role)
}

func (rc *RoleController) GetAllRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := rc.RoleService.GetAllRoles()
	if err != nil {
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to fetch roles", err)
		return
	}

	helper.WriteJsonSucResp(w, http.StatusOK, "Roles fetched successfully", roles)
}

func (rc *RoleController) CreateRole(w http.ResponseWriter, r *http.Request) {
	payload := r.Context().Value("payload").(dto.CreateRoleRequestDTO)

	role, err := rc.RoleService.CreateRole(payload.Name, payload.Description)
	if err != nil {
		if errors.Is(err, db.ErrRoleAlreadyExists) {
			helper.WriteJsonErrResponse(w, http.StatusConflict, "Role already exists", err)
			return
		}
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to create role", err)
		return
	}

	helper.WriteJsonSucResp(w, http.StatusCreated, "Role created successfully", role)
}

func (rc *RoleController) UpdateRole(w http.ResponseWriter, r *http.Request) {
	roleId := chi.URLParam(r, "id")
	if roleId == "" {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Role ID is required", fmt.Errorf("missing role ID"))
		return
	}

	id, err := strconv.ParseInt(roleId, 10, 64)
	if err != nil {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid role ID", err)
		return
	}

	payload := r.Context().Value("payload").(dto.UpdateRoleRequestDTO)

	role, err := rc.RoleService.UpdateRole(id, payload.Name, payload.Description)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			helper.WriteJsonErrResponse(w, http.StatusNotFound, "Role not found", fmt.Errorf("role with ID %s not found", roleId))
			return
		}
		if errors.Is(err, db.ErrRoleAlreadyExists) {
			helper.WriteJsonErrResponse(w, http.StatusConflict, "Role name already exists", err)
			return
		}
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to update role", err)
		return
	}

	helper.WriteJsonSucResp(w, http.StatusOK, "Role updated successfully", role)
}

func (rc *RoleController) DeleteRole(w http.ResponseWriter, r *http.Request) {
	roleId := chi.URLParam(r, "id")
	if roleId == "" {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Role ID is required", fmt.Errorf("missing role ID"))
		return
	}

	id, err := strconv.ParseInt(roleId, 10, 64)
	if err != nil {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid role ID", err)
		return
	}

	err = rc.RoleService.DeleteRoleById(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			helper.WriteJsonErrResponse(w, http.StatusNotFound, "Role not found", fmt.Errorf("role with ID %s not found", roleId))
			return
		}
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to delete role", err)
		return
	}

	helper.WriteJsonSucResp(w, http.StatusOK, "Role deleted successfully", nil)
}

func (rc *RoleController) GetRolePermissions(w http.ResponseWriter, r *http.Request) {
	roleId := chi.URLParam(r, "id")
	if roleId == "" {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Role ID is required", fmt.Errorf("missing role ID"))
		return
	}

	id, err := strconv.ParseInt(roleId, 10, 64)
	if err != nil {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid role ID", err)
		return
	}

	rolePermissions, err := rc.RoleService.GetRolePermissions(id)
	if err != nil {
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to fetch role permissions", err)
		return
	}

	helper.WriteJsonSucResp(w, http.StatusOK, "Role permissions fetched successfully", rolePermissions)
}

func (rc *RoleController) AssignPermissionToRole(w http.ResponseWriter, r *http.Request) {
	roleId := chi.URLParam(r, "id")
	if roleId == "" {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Role ID is required", fmt.Errorf("missing role ID"))
		return
	}

	id, err := strconv.ParseInt(roleId, 10, 64)
	if err != nil {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid role ID", err)
		return
	}

	payload := r.Context().Value("payload").(dto.AssignPermissionRequestDTO)

	rolePermission, err := rc.RoleService.AddPermissionToRole(id, payload.PermissionId)
	if err != nil {
		if errors.Is(err, db.ErrRoleAlreadyAssigned) {
			helper.WriteJsonErrResponse(w, http.StatusConflict, "Permission is already assigned to role", err)
			return
		}
		if errors.Is(err, db.ErrReferenceNotFound) {
			helper.WriteJsonErrResponse(w, http.StatusNotFound, "Role or permission not found", err)
			return
		}
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to assign permission to role", err)
		return
	}

	helper.WriteJsonSucResp(w, http.StatusCreated, "Permission assigned to role successfully", rolePermission)
}

func (rc *RoleController) RemovePermissionFromRole(w http.ResponseWriter, r *http.Request) {
	roleId := chi.URLParam(r, "id")
	if roleId == "" {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Role ID is required", fmt.Errorf("missing role ID"))
		return
	}

	id, err := strconv.ParseInt(roleId, 10, 64)
	if err != nil {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid role ID", err)
		return
	}

	payload := r.Context().Value("payload").(dto.RemovePermissionRequestDTO)

	err = rc.RoleService.RemovePermissionFromRole(id, payload.PermissionId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			helper.WriteJsonErrResponse(w, http.StatusNotFound, "Role permission mapping not found", err)
			return
		}
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to remove permission from role", err)
		return
	}

	helper.WriteJsonSucResp(w, http.StatusOK, "Permission removed from role successfully", nil)
}

func (rc *RoleController) GetAllRolePermissions(w http.ResponseWriter, r *http.Request) {
	rolePermissions, err := rc.RoleService.GetAllRolePermissions()
	fmt.Println("rolePermission here : ", rolePermissions)
	if err != nil {
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to fetch all role permissions", err)
		return
	}

	helper.WriteJsonSucResp(w, http.StatusOK, "All role permissions fetched successfully", rolePermissions)
}

func (rc *RoleController) GetMyRoles(w http.ResponseWriter, r *http.Request) {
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

	roles, err := rc.RoleService.GetUserRoles(userId)
	if err != nil {
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to fetch user roles", err)
		return
	}

	helper.WriteJsonSucResp(w, http.StatusOK, "User roles fetched successfully", roles)
}
