package controllers

import (
	"fmt"
	"goMod/service"
	"net/http"
	"strconv"
	 "goMod/utils/helper"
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

func (rc *RoleController) GetRoleById(w http.ResponseWriter, r *http.Request) {
	roleId := chi.URLParam(r, "id") // Extract role ID from URL parameters
	if roleId == "" {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Role ID is required", fmt.Errorf("missing role ID"))
		return
	}
	fmt.Println("roleId is : ",roleId)
	id, err := strconv.ParseInt(roleId, 10, 64)
	if err != nil {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid role ID", err)
		return
	}
	role, err := rc.RoleService.GetRoleById(id)
	if err != nil {
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to fetch role", err)
		return
	}

	if role == nil {
		helper.WriteJsonErrResponse(w, http.StatusNotFound, "Role not found", fmt.Errorf("role with ID %d not found", roleId))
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