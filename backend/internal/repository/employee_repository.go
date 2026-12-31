package repository

import (
	"database/sql"
	"erec/m/internal/model"
	"errors"
)

type EmployeeRepository struct {
	db *sql.DB
}

func NewEmployeeRepository(db *sql.DB) *EmployeeRepository {
	return &EmployeeRepository{db: db}
}

func(r *EmployeeRepository) Create(employee *model.Employee) (returnErr error) {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func ()  {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			returnErr = errors.Join(returnErr, rollbackErr)
		}
	}()

	res, err := tx.Exec(`INSERT INTO employees (fullname, phone, phone2, address, birth_date, user_id, department_id, position_id) VALUES (?,?,?,?,?,?,?,?)`, employee.Fullname, employee.Phone, employee.Phone2, employee.Address,employee.BirthDate,employee.UserID,employee.DepartmentID,employee.PositionID)
	if  err != nil {
		return err
	}
	id, err := res.LastInsertId()
	employee.ID = uint(id)
	if err := tx.QueryRow(`SELECT created_at FROM employees WHERE id = ?`, employee.ID).Scan(&employee.CreatedAt); err != nil {
		return 
	}
	return tx.Commit()
}

func(r *EmployeeRepository) GetByID(id uint) (*model.Employee, error) {
	var employee model.Employee
	err := r.db.QueryRow(`SELECT id,fullname,phone,phone2,address,birth_date,user_id,department_id,position_id FROM employees WHERE id = ? AND deleted_at IS NULL`, id).Scan(
		&employee.ID,
		&employee.Fullname,
		&employee.Phone,
		&employee.Phone2,
		&employee.Address,
		&employee.BirthDate,
		&employee.UserID,
		&employee.DepartmentID,
		&employee.PositionID,
	)
	if err != nil {
		return nil, err
	}
	return &employee, nil
}

func(r *EmployeeRepository) UpdateEmployee(employee *model.Employee) (bool, error) {
	res, err :=r.db.Exec(
		`UPDATE employees SET fullname = ?, phone = ?, phone2 = ?, address = ?,birth_date = ?, department_id = ?, position_id = ? WHERE id = ? AND deleted_at IS NULL`,
		employee.Fullname,
		employee.Phone,
		employee.Phone2,
		employee.Address,
		employee.BirthDate,
		employee.DepartmentID,
		employee.PositionID,
		employee.ID,
	)
	if err != nil {
		return false, err
	}
	count, err := res.RowsAffected()
	if count > 0 {
		return true, nil
	}

	var exists bool
	if err := r.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM employees WHERE id = ? AND deleted_at IS NULL)`, employee.ID).Scan(exists); err != nil {
		return false, err
	}
	return exists, nil
}

func(r *EmployeeRepository) Delete(id uint) (bool, error) {
	res, err := r.db.Exec(`UPDATE employees SET deleted_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL`, id)
	if err != nil {
		return false,err
	}

	count, err := res.RowsAffected()
	return count > 0, err
}