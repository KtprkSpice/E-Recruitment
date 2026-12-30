package repository

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"erec/m/internal/model"
	"errors"
	"fmt"
)

type PositionRepository struct {
	db *sql.DB
}

func NewPositionRepository(db *sql.DB) *PositionRepository {
	return &PositionRepository{db: db}
}

func (r *PositionRepository) Create(position *model.Position) (returnErr error) {
	token := make([]byte, 16)
	if _, err := rand.Read(token); err != nil {
		return err
	}
	tempCode := "POS-PENDING-" + hex.EncodeToString(token)

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			returnErr = errors.Join(returnErr, rollbackErr)
		}
	}()

	res, err := tx.Exec(
		`INSERT INTO positions (department_id, code, name, description) VALUES (?, ?, ?, ?)`,
		position.DepartmentID,
		tempCode,
		position.Name,
		position.Description,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}

	position.ID = uint(id)
	position.Code = fmt.Sprintf("POS-%04d", id)
	if _, err := tx.Exec(`UPDATE positions SET code = ? WHERE id = ?`, position.Code, position.ID); err != nil {
		return err
	}
	if err := tx.QueryRow(`SELECT created_at FROM positions WHERE id = ?`, position.ID).Scan(&position.CreatedAt); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PositionRepository) GetByID(positionID uint) (*model.Position, error) {
	var position model.Position
	var description sql.NullString
	err := r.db.QueryRow(`
	SELECT id, department_id, code, name, description, created_at
	FROM positions
	WHERE id = ? AND deleted_at IS NULL`, positionID).Scan(
		&position.ID,
		&position.DepartmentID,
		&position.Code,
		&position.Name,
		&description,
		&position.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if description.Valid {
		position.Description = description.String
	}

	return &position, nil
}

func (r *PositionRepository) UpdatePosition(position *model.Position) (bool, error) {
	res, err := r.db.Exec(
		`UPDATE positions
		 SET department_id = ?, name = ?, description = ?
		 WHERE id = ? AND deleted_at IS NULL`,
		position.DepartmentID,
		position.Name,
		position.Description,
		position.ID,
	)
	if err != nil {
		return false, err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}

	var exists bool
	if err := r.db.QueryRow(
		`SELECT EXISTS (SELECT 1 FROM positions WHERE id = ? AND deleted_at IS NULL)`, position.ID).Scan(&exists); err != nil {
		return false, err
	}

	return exists, nil
}

func (r *PositionRepository) Delete(id uint) (bool, error) {
	res, err := r.db.Exec(`UPDATE positions SET deleted_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL`, id)
	if err != nil {
		return false, err
	}
	count, err := res.RowsAffected()
	return count > 0, err
}