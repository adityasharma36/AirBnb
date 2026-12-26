package db

import (
	"database/sql"
	"errors"
	"goMod/model"
	"time"

	mysql "github.com/go-sql-driver/mysql"
)

type RolePermissionRepository interface {
	GetRolePermissionById(id int64) (*model.RolePermission, error)
	GetRolePermissionByRoleId(roleId int64) ([]*model.RolePermission, error)
	AddPermissionToRole(roleId int64, permissionId int64) (*model.RolePermission, error)
	RemovePermissionFromRole(roleId int64, permissionId int64) error
	GetAllRolePermissions() ([]*model.RolePermission, error)
}


// TODO


type RolePermissionRepositoryImpl struct {
	db *sql.DB
}

func NewRolePermissionRepository(_db *sql.DB) RolePermissionRepository {
	return &RolePermissionRepositoryImpl{
		db: _db,
	}
}

func (rp *RolePermissionRepositoryImpl) GetRolePermissionById(id int64) (*model.RolePermission, error) {
	query := "SELECT id, role_id, permission_id, created_at, updated_at FROM role_permissions WHERE id = ?"
	row := rp.db.QueryRow(query, id)

	rolePermission := &model.RolePermission{}
	if err := row.Scan(&rolePermission.Id, &rolePermission.RoleId, &rolePermission.PermissionId, &rolePermission.CreatedAt, &rolePermission.UpdatedAt); err != nil {
		return nil, err
	}
	return rolePermission, nil
}

func (rp *RolePermissionRepositoryImpl) GetRolePermissionByRoleId(roleId int64) ([]*model.RolePermission, error) {
	query := "SELECT id, role_id, permission_id, created_at, updated_at FROM role_permissions WHERE role_id = ?"
	rows, err := rp.db.Query(query, roleId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rolePermissions []*model.RolePermission
	for rows.Next() {
		rolePermission := &model.RolePermission{}
		if err := rows.Scan(&rolePermission.Id, &rolePermission.RoleId, &rolePermission.PermissionId, &rolePermission.CreatedAt, &rolePermission.UpdatedAt); err != nil {
			return nil, err
		}
		rolePermissions = append(rolePermissions, rolePermission)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return rolePermissions, nil
}

func (rp *RolePermissionRepositoryImpl) AddPermissionToRole(roleId int64, permissionId int64) (*model.RolePermission, error) {
	query := "INSERT INTO role_permissions (role_id, permission_id, created_at, updated_at) VALUES (?, ?, NOW(), NOW())"
	result, err := rp.db.Exec(query, roleId, permissionId)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) {
			if mysqlErr.Number == 1062 {
				return nil, ErrRoleAlreadyAssigned
			}
			if mysqlErr.Number == 1452 {
				return nil, ErrReferenceNotFound
			}
		}
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	now := time.Now().Format(time.RFC3339)
	return &model.RolePermission{
		Id:           id,
		RoleId:       roleId,
		PermissionId: permissionId,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

func (rp *RolePermissionRepositoryImpl) RemovePermissionFromRole(roleId int64, permissionId int64) error {
	query := "DELETE FROM role_permissions WHERE role_id = ? AND permission_id = ?"
	result, err := rp.db.Exec(query, roleId, permissionId)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (rp *RolePermissionRepositoryImpl) GetAllRolePermissions() ([]*model.RolePermission, error) {
	query := "SELECT id, role_id, permission_id, created_at, updated_at FROM role_permissions"
	
	rows, err := rp.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rolePermissions []*model.RolePermission
	for rows.Next() {
		rolePermission := &model.RolePermission{}
		if err := rows.Scan(&rolePermission.Id, &rolePermission.RoleId, &rolePermission.PermissionId, &rolePermission.CreatedAt, &rolePermission.UpdatedAt); err != nil {
			return nil, err
		}
		rolePermissions = append(rolePermissions, rolePermission)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return rolePermissions, nil
}