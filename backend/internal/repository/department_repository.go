package repository

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"erec/m/internal/model"
	"errors"
	"fmt"
)

type DepartmentReppository struct {
	db *sql.DB
}

func NewDepartmentRepository(db *sql.DB) *DepartmentReppository {
	return &DepartmentReppository{db: db}
}

func (r *DepartmentReppository) Create(department *model.Department) (returnErr error) {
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

func (r *DepartmentReppository) ListDepartmentByID(departmentID uint) ([]model.Department, error) {
	rows, err := r.db.Query(`SELECT id, code, name, description, manager_id, created_at FROM departments WHERE id = ? ORDER BY code`, departmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	departments := make([]model.Department, 0)
	for rows.Next() {
		var department model.Department
		if err := rows.Scan(&department.ID, &department.Code, &department.Name, &department.Description, &department.ManagerID, &department.CreatedAt); err != nil {
			return nil, err
		}
		departments = append(departments, department)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return departments, nil
}

func (r *DepartmentReppository) UpdateDepartment(department *model.Department) (bool, error) {
	res, err := r.db.Exec(`UPDATE departments SET code = ?, name = ?, description = ?, manager_id = ?`, department.Code, department.Name, department.Description, department.ManagerID)
	if err != nil {
		return false, err
	}
	count, err := res.RowsAffected()
	return count > 0, err
}

func (r *DepartmentReppository) Delete(id uint) (bool, error) {
	res, err := r.db.Exec(`DELETE FROM departments WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	count, err := res.RowsAffected()
	return count > 0, err
}
