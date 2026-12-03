package service

import (
	repositories "goMod/db/repositories"
	"goMod/model"
)

type RoleService interface {
	GetRoleById(id int64) (*model.Role, error)
	GetRoleByName(name string) (*model.Role, error)
	GetAllRoles() ([]*model.Role, error)
	CreateRole(name string, description string) (*model.Role, error)
	DeleteRoleById(id int64) error
	UpdateRole(id int64, name string, description string) (*model.Role, error)
	GetRolePermissions(roleId int64) ([]*model.RolePermission, error)
	AddPermissionToRole(roleId int64, permissionId int64) (*model.RolePermission, error)
}

type RoleServiceImpl struct {
	roleRepository           repositories.RolesRepository
	rolePermissionRepository repositories.RolePermissionRepository
}

func NewRoleService(roleRepo repositories.RolesRepository) RoleService {
	return &RoleServiceImpl{
		roleRepository: roleRepo,
	}
}

func (s *RoleServiceImpl) GetRoleById(id int64) (*model.Role, error) {
	return s.roleRepository.GetRoleById(id)
}

func (s *RoleServiceImpl) GetRoleByName(name string) (*model.Role, error) {
	return s.roleRepository.GetRoleByName(name)
}

func (s *RoleServiceImpl) GetAllRoles() ([]*model.Role, error) {
	return s.roleRepository.GetAllRole()
}

func (s *RoleServiceImpl) CreateRole(name string, description string) (*model.Role, error) {
	return s.roleRepository.CreatedRole(name, description)
}

func (s *RoleServiceImpl) DeleteRoleById(id int64) error {
	return s.roleRepository.DeleteRoleById(id)
}

func (s *RoleServiceImpl) UpdateRole(id int64, name string, description string) (*model.Role, error) {

	return s.roleRepository.UpdateRole(id, name, description)
}

func (s *RoleServiceImpl) GetRolePermissions(roleId int64) ([]*model.RolePermission, error) {
	return s.rolePermissionRepository.GetRolePermissionByRoleId(roleId)
}

func (s *RoleServiceImpl) AddPermissionToRole(roleId int64, permissionId int64) (*model.RolePermission, error) {
	return s.rolePermissionRepository.AddPermissionToRole(roleId, permissionId)
}