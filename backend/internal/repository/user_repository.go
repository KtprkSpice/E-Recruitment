package repository

import (
	"database/sql"
	"erec/m/internal/model"
	"errors"
)

var ErrApplicantRoleNotFound = errors.New("applicant role not found")

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// CreateWithApplicantRole menyimpan user dan role default dalam satu transaksi.
func (r *UserRepository) CreateWithApplicantRole(user *model.User) (returnErr error) {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			returnErr = errors.Join(returnErr, rollbackErr)
		}
	}()

	result, err := tx.Exec(
		`INSERT INTO users (email, password) VALUES (?, ?)`,
		user.Email,
		user.Password,
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = uint(id)

	roleResult, err := tx.Exec(
		`INSERT INTO user_role (user_id, role_id)
		 SELECT ?, id FROM roles WHERE name = ? AND deleted_at IS NULL`,
		user.ID,
		"applicant",
	)
	if err != nil {
		return err
	}
	rowsAffected, err := roleResult.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected != 1 {
		return ErrApplicantRoleNotFound
	}

	if err := tx.QueryRow(
		`SELECT created_at, updated_at FROM users WHERE id = ?`,
		user.ID,
	).Scan(&user.CreatedAt, &user.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit()
}
