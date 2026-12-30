package repository

import (
	"database/sql"
	"erec/m/internal/model"
)

type UserRoleRepository struct {
	db *sql.DB
}

func NewUserRoleRepository(db *sql.DB) *UserRoleRepository {
	return &UserRoleRepository{db: db}
}

func (r *UserRoleRepository) Create(userRole *model.UserRole) error {
	result, err := r.db.Exec(`INSERT INTO user_role (user_id, role_id) VALUES (?, ?)`, userRole.UserID, userRole.RoleID)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	userRole.ID = uint(id)
	return r.db.QueryRow(`SELECT created_at FROM user_role WHERE id = ?`, userRole.ID).Scan(&userRole.CreatedAt)
}

func (r *UserRoleRepository) ListByUserID(userID uint) ([]model.UserRole, error) {
	rows, err := r.db.Query(`SELECT id, user_id, role_id, created_at FROM user_role WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	userRoles := make([]model.UserRole, 0)
	for rows.Next() {
		var userRole model.UserRole
		if err := rows.Scan(&userRole.ID, &userRole.UserID, &userRole.RoleID, &userRole.CreatedAt); err != nil {
			return nil, err
		}
		userRoles = append(userRoles, userRole)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return userRoles, nil
}

func (r *UserRoleRepository) UpdateRole(id, roleID uint) (bool, error) {
	result, err := r.db.Exec(`UPDATE user_role SET role_id = ? WHERE id = ?`, roleID, id)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}

func (r *UserRoleRepository) Delete(id uint) (bool, error) {
	result, err := r.db.Exec(`DELETE FROM user_role WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}
