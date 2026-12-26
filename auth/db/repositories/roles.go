package db

import (
	"database/sql"
	"errors"
	"fmt"
	"goMod/model"

	mysql "github.com/go-sql-driver/mysql"
)

var ErrRoleAlreadyExists = errors.New("role already exists")

type RolesRepository interface{
	GetRoleById(id int64) (*model.Role,error)
	GetRoleByName(name string) (*model.Role,error)
	GetAllRole()([]*model.Role,error)
	CreatedRole(name string , description string) (*model.Role,error)
	DeleteRoleById(id int64) (error)
	UpdateRole(id int64 ,name string, descripton string) (*model.Role,error)
}

type RolesRepositoryImpl struct{
	db *sql.DB
}

func NewRoleRepository(_db *sql.DB) RolesRepository {
	return &RolesRepositoryImpl{
		db: _db,
	}
}
func (r * RolesRepositoryImpl) GetRoleById(id int64) (*model.Role,error){

	query := `SELECT id,name , description ,created_at,updated_at FROM roles WHERE id = ?`

	role := &model.Role{};

	err := r.db.QueryRow(query,id).Scan(&role.Id,&role.Name,&role.Description,&role.CreatedAt,&role.UpdatedAt);

	if err != nil{
		if errors.Is(err,sql.ErrNoRows){
			return nil,sql.ErrNoRows
		}
		return nil, fmt.Errorf("fetch role by id: %w", err)
	}
	return role,nil;

}
func (r* RolesRepositoryImpl) GetRoleByName(name string) (*model.Role,error){

	query := `SELECT id, name , description,created_at,updated_at FROM roles WHERE name = ?`
	row := r.db.QueryRow(query,name)
	role := &model.Role{};

	if err := row.Scan(&role.Id,&role.Name,&role.Description,&role.CreatedAt,&role.UpdatedAt); err != nil{
		return nil,err
	}
	return role,nil;
}
func (r * RolesRepositoryImpl ) GetAllRole() ([]*model.Role,error){
	query := `SELECT id ,name,description,created_at,updated_at from roles`;

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var roles []*model.Role

	for rows.Next(){
		role := &model.Role{}
		if err := rows.Scan(&role.Id,&role.Name,&role.Description,&role.CreatedAt,&role.UpdatedAt); err != nil{
			return nil,err
		}
		roles = append(roles, role);
	}
	if err := rows.Err() ; err != nil{
		return nil,err
	}
	return roles,nil
}

func (r * RolesRepositoryImpl) CreatedRole(name string, description string) (*model.Role,error){
	query := `INSERT into roles (name,description,created_at,updated_at) values (?,?,NOW(),NOW())`

	result,err := r.db.Exec(query,name,description);

	if err != nil{
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil, ErrRoleAlreadyExists
		}
		return nil,err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &model.Role{
		Id: id,
		Name: name,
		Description: description,
		CreatedAt: "",
		UpdatedAt: "",
	},nil; 
}
func (r* RolesRepositoryImpl) DeleteRoleById(id int64) error {
	query := `DELETE FROM roles WHERE id = ?`;

	result , err := r.db.Exec(query,id);

	if err != nil{
		return err;
	}
	rowAffectd , err := result.RowsAffected()

	if err != nil{
		return err
	}
	if rowAffectd ==0 {
		return sql.ErrNoRows
	}
	return nil;
}

func (r *RolesRepositoryImpl) UpdateRole(id int64, name string, description string) (*model.Role, error) {

	query := `UPDATE roles SET name = ?, description = ?, updated_at = NOW() WHERE id = ?`

	result, err := r.db.Exec(query, name, description, id)

	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil, ErrRoleAlreadyExists
		}
		return nil, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rowsAffected == 0 {
		return nil, sql.ErrNoRows
	}
	return r.GetRoleById(id)
}