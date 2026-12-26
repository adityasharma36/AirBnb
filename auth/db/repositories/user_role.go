package db

import (
	"database/sql"
	"errors"
	"fmt"
	"goMod/model"
	"strings"

	mysql "github.com/go-sql-driver/mysql"
)

var (
	ErrRoleAlreadyAssigned = errors.New("role already assigned to user")
	ErrReferenceNotFound   = errors.New("referenced user or role not found")
)

type UserRoleRepository interface {
	GetUserRoles(userId int64) ([]*model.Role, error)
	AssignRoleToUser(userId int64, roleId int64) error
	RemoveRoleFromUser(userId int64, roleId int64) error
	GetUserPermissions(userId int64) ([]*model.Permission, error)
	HasPermission(userId int64, permissionName string) (bool, error)
	HasRole(userId int64, roleName string) (bool, error)
	HasAllRoles(userId int64, roleNames []string) (bool, error)
	HasAnyRoles(userId int64, roleNames []string) (bool, error)
	AssignDefaultRole(userId int64) error
}

type UserRoleRepositoryImpl struct {
	db *sql.DB
}

func NewUserRoleRepository(_db *sql.DB) UserRoleRepository {
	return &UserRoleRepositoryImpl{
		db: _db,
	}
}

func (u *UserRoleRepositoryImpl) HasAllRoles(userId int64, roleNames []string) (bool, error) {

	if len(roleNames) == 0 {
		return true, nil
	}

	placeholders := strings.TrimRight(strings.Repeat("?,", len(roleNames)), ",")

	query := `
		SELECT COUNT(DISTINCT r.name) = ?
		FROM user_roles ur
		INNER JOIN roles r ON ur.role_id = r.id
		WHERE ur.user_id = ? AND r.name IN (` + placeholders + `)
	`

	args := []interface{}{len(roleNames), userId}

	for _, role := range roleNames {
		args = append(args, role)
	}

	var hasAllRoles bool

	err := u.db.QueryRow(query, args...).Scan(&hasAllRoles)
	if err != nil {
		return false, err
	}

	return hasAllRoles, nil
}

func (u *UserRoleRepositoryImpl) HasAnyRoles(userId int64, roleNames []string) (bool, error) {

	if len(roleNames) == 0 {
        return true, nil // If no roles are specified, return true
    }
	placeholders := strings.TrimRight(strings.Repeat("?,", len(roleNames)), ",")
	query := fmt.Sprintf("SELECT COUNT(*) > 0 FROM user_roles ur INNER JOIN roles r ON ur.role_id = r.id WHERE ur.user_id = ? AND r.name IN (%s)", placeholders)

	args := make([]interface{}, 0, 1+len(roleNames))
	args = append(args, userId)
	for _, roleName := range roleNames {
		args = append(args, roleName)
	}
	row := u.db.QueryRow(query, args...)

    var hasAnyRole bool 
    if err := row.Scan(&hasAnyRole); err != nil {
        if err == sql.ErrNoRows {
            return false, nil // No roles found for the user
        }
        return false, err // Return any other error
    }

    return hasAnyRole, nil
}

func (u *UserRoleRepositoryImpl) GetUserRoles(userId int64) ([]*model.Role, error) {

	query := `
		SELECT r.id, r.name, r.description, r.created_at, r.updated_at
		FROM user_roles ur
		JOIN roles r ON ur.role_id = r.id
		WHERE ur.user_id = ?
	`

	rows, err := u.db.Query(query, userId)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var roles []*model.Role

	for rows.Next() {
		role := &model.Role{}

		if err := rows.Scan(
			&role.Id,
			&role.Name,
			&role.Description,
			&role.CreatedAt,
			&role.UpdatedAt,
		); err != nil {
			return nil, err
		}

		roles = append(roles, role)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return roles, nil
}

func (u *UserRoleRepositoryImpl) AssignRoleToUser(userId int64, roleId int64) error {

	query := "INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)"

	_, err := u.db.Exec(query, userId, roleId)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) {
			if mysqlErr.Number == 1062 {
				return ErrRoleAlreadyAssigned
			}
			if mysqlErr.Number == 1452 {
				return ErrReferenceNotFound
			}
		}
		return err
	}

	return nil
}
func (u *UserRoleRepositoryImpl) AssignDefaultRole(userId int64) error {
	query := `
		INSERT INTO user_roles (user_id, role_id)
		SELECT ?, id FROM roles WHERE name = 'user'
	`

	result, err := u.db.Exec(query, userId)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) {
			if mysqlErr.Number == 1062 {
				return ErrRoleAlreadyAssigned
			}
			if mysqlErr.Number == 1452 {
				return ErrReferenceNotFound
			}
		}
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("%w: user", ErrDefaultRoleNotFound)
	}
	return nil
}

func (u *UserRoleRepositoryImpl) RemoveRoleFromUser(userId int64, roleId int64) error {

	query := "DELETE FROM user_roles WHERE user_id = ? AND role_id = ?"

	_, err := u.db.Exec(query, userId, roleId)
	if err != nil {
		return err
	}

	return nil
}

func (u *UserRoleRepositoryImpl) GetUserPermissions(userId int64) ([]*model.Permission, error) {

	query := `
		SELECT p.id, p.name, p.description, p.resource, p.action, p.created_at, p.updated_at
		FROM user_roles ur
		INNER JOIN role_permissions rp ON ur.role_id = rp.role_id
		INNER JOIN permissions p ON rp.permission_id = p.id
		WHERE ur.user_id = ?
	`

	rows, err := u.db.Query(query, userId)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var permissions []*model.Permission

	for rows.Next() {
		permission := &model.Permission{}

		if err := rows.Scan(
			&permission.Id,
			&permission.Name,
			&permission.Description,
			&permission.Resource,
			&permission.Action,
			&permission.CreatedAt,
			&permission.UpdatedAt,
		); err != nil {
			return nil, err
		}

		permissions = append(permissions, permission)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return permissions, nil
}

func (u *UserRoleRepositoryImpl) HasPermission(userId int64, permissionName string) (bool, error) {

	query := `
		SELECT COUNT(*) > 0
		FROM user_roles ur
		INNER JOIN role_permissions rp ON ur.role_id = rp.role_id
		INNER JOIN permissions p ON rp.permission_id = p.id
		WHERE ur.user_id = ? AND p.name = ?
	`

	var exists bool

	err := u.db.QueryRow(query, userId, permissionName).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (u *UserRoleRepositoryImpl) HasRole(userId int64, roleName string) (bool, error) {

	query := `
		SELECT COUNT(*) > 0
		FROM user_roles ur
		INNER JOIN roles r ON ur.role_id = r.id
		WHERE ur.user_id = ? AND r.name = ?
	`

	var exists bool

	err := u.db.QueryRow(query, userId, roleName).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
