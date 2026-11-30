package db

import "goMod/model"

type RolePermissionRepository interface {
	GetRolePermissionById(id int64) (*model.RolePermission, error)
	GetRolePermissionByRoleId(roleId int64) ([]*model.RolePermission, error)
	AddPermissionToRole(roleId int64, permissionId int64) (*model.RolePermission, error)
	RemovePermissionFromRole(roleId int64, permissionId int64) error
	GetAllRolePermissions() ([]*model.RolePermission, error)
}

// TODO