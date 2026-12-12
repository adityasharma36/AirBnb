
package db

import (
	"database/sql"
	"errors"
	"fmt"
	"goMod/model"
)

type permissionRepository interface {
	GetPermissionById(id int64) (*model.Permission, error)
	GetPermissionByName(name string) (*model.Permission, error)
	GetAllPermission() ([]*model.Permission, error)
	CreatePermission(name, description, resource, action string) (*model.Permission, error)
	DeletePermissionById(id int64) error
	UpdatePermission(id int64, name, description, resource, action string) (*model.Permission, error)
}

type permissionRepositoryImpl struct {
	db *sql.DB
}

func NewPermissionRepository(_db *sql.DB) permissionRepository {
	return &permissionRepositoryImpl{
		db: _db,
	}
}

// Get Permission By ID
func (p *permissionRepositoryImpl) GetPermissionById(id int64) (*model.Permission, error) {

	query := `SELECT id, name, description, resource, action, created_at, updated_at
	          FROM permissions WHERE id = ?`

	permis := &model.Permission{}

	err := p.db.QueryRow(query, id).Scan(
		&permis.Id,
		&permis.Name,
		&permis.Description,
		&permis.Resource,
		&permis.Action,
		&permis.CreatedAt,
		&permis.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, fmt.Errorf("failed to get permission: %w", err)
	}

	return permis, nil
}

// Get Permission By Name
func (p *permissionRepositoryImpl) GetPermissionByName(name string) (*model.Permission, error) {

	query := `SELECT id, name, description, resource, action, created_at, updated_at
	          FROM permissions WHERE name = ?`

	permis := &model.Permission{}

	err := p.db.QueryRow(query, name).Scan(
		&permis.Id,
		&permis.Name,
		&permis.Description,
		&permis.Resource,
		&permis.Action,
		&permis.CreatedAt,
		&permis.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return permis, nil
}

// Get All Permissions
func (p *permissionRepositoryImpl) GetAllPermission() ([]*model.Permission, error) {

	query := `SELECT id, name, description, resource, action, created_at, updated_at
	          FROM permissions`

	rows, err := p.db.Query(query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var permissions []*model.Permission

	for rows.Next() {

		permis := &model.Permission{}

		if err := rows.Scan(
			&permis.Id,
			&permis.Name,
			&permis.Description,
			&permis.Resource,
			&permis.Action,
			&permis.CreatedAt,
			&permis.UpdatedAt,
		); err != nil {
			return nil, err
		}

		permissions = append(permissions, permis)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return permissions, nil
}

// Create Permission
func (p *permissionRepositoryImpl) CreatePermission(name, description, resource, action string) (*model.Permission, error) {

	query := `INSERT INTO permissions
	          (name, description, resource, action, created_at, updated_at)
	          VALUES (?, ?, ?, ?, NOW(), NOW())`

	result, err := p.db.Exec(query, name, description, resource, action)

	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()

	if err != nil {
		return nil, err
	}

	return &model.Permission{
		Id:          id,
		Name:        name,
		Description: description,
		Resource:    resource,
		Action:      action,
	}, nil
}

// Delete Permission By ID
func (p *permissionRepositoryImpl) DeletePermissionById(id int64) error {

	query := `DELETE FROM permissions WHERE id = ?`

	result, err := p.db.Exec(query, id)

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

// Update Permission
func (p *permissionRepositoryImpl) UpdatePermission(id int64, name, description, resource, action string) (*model.Permission, error) {

	query := `UPDATE permissions
	          SET name = ?, description = ?, resource = ?, action = ?, updated_at = NOW()
	          WHERE id = ?`

	result, err := p.db.Exec(query, name, description, resource, action, id)

	if err != nil {
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, sql.ErrNoRows
	}

	return &model.Permission{
		Id:          id,
		Name:        name,
		Description: description,
		Resource:    resource,
		Action:      action,
	}, nil
}
