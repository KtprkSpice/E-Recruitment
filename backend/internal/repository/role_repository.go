package repository

import (
	"database/sql"
	"erec/m/internal/model"
)

type RoleRepository struct {
	db *sql.DB
}

func NewRoleRepository(db *sql.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

func (r *RoleRepository) Create(role *model.Role) error {
	query := `INSERT INTO roles (name, created_at, updated_at) VALUES (?, ?, ?)`
	result, err := r.db.Exec(query, role.Name, role.CreatedAt, role.UpdatedAt)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	role.ID = uint(id)
	return nil
}
