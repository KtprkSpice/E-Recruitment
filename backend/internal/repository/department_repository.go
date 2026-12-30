package repository

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"erec/m/internal/model"
	"errors"
	"fmt"
)

type DepartmentRepository struct {
	db *sql.DB
}

func NewDepartmentRepository(db *sql.DB) *DepartmentRepository {
	return &DepartmentRepository{db: db}
}

func (r *DepartmentRepository) Create(department *model.Department) (returnErr error) {
	token := make([]byte, 16)
	if _, err := rand.Read(token); err != nil {
		return err
	}
	temporaryCode := "DEPT-PENDING-" + hex.EncodeToString(token)

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			returnErr = errors.Join(returnErr, rollbackErr)
		}
	}()

	var managerID sql.NullInt64
	if department.ManagerID != 0 {
		managerID = sql.NullInt64{Int64: int64(department.ManagerID), Valid: true}
	}

	res, err := tx.Exec(
		`INSERT INTO departments (code, name, description, manager_id) VALUES (?, ?, ?, ?)`,
		temporaryCode,
		department.Name,
		department.Description,
		managerID,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}

	department.ID = uint(id)
	department.Code = fmt.Sprintf("DEPT-%04d", id)
	if _, err := tx.Exec(`UPDATE departments SET code = ? WHERE id = ?`, department.Code, department.ID); err != nil {
		return err
	}
	if err := tx.QueryRow(`SELECT created_at FROM departments WHERE id = ?`, department.ID).Scan(&department.CreatedAt); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *DepartmentRepository) GetByID(departmentID uint) (*model.Department, error) {
	var department model.Department
	var description sql.NullString
	var managerID sql.NullInt64
	err := r.db.QueryRow(
		`SELECT id, code, name, description, manager_id, created_at
		 FROM departments WHERE id = ? AND deleted_at IS NULL`,
		departmentID,
	).Scan(
		&department.ID,
		&department.Code,
		&department.Name,
		&description,
		&managerID,
		&department.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if description.Valid {
		department.Description = description.String
	}
	if managerID.Valid {
		department.ManagerID = uint(managerID.Int64)
	}
	return &department, nil
}

func (r *DepartmentRepository) UpdateDepartment(department *model.Department) (bool, error) {
	var managerID sql.NullInt64
	if department.ManagerID != 0 {
		managerID = sql.NullInt64{Int64: int64(department.ManagerID), Valid: true}
	}

	res, err := r.db.Exec(
		`UPDATE departments
		 SET name = ?, description = ?, manager_id = ?
		 WHERE id = ? AND deleted_at IS NULL`,
		department.Name,
		department.Description,
		managerID,
		department.ID,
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
	if err := r.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM departments WHERE id = ? AND deleted_at IS NULL)`, department.ID).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (r *DepartmentRepository) Delete(id uint) (bool, error) {
	res, err := r.db.Exec(`UPDATE departments SET deleted_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL`, id)
	if err != nil {
		return false, err
	}
	count, err := res.RowsAffected()
	return count > 0, err
}
