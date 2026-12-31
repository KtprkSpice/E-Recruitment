package repository

import (
	"database/sql"
	"erec/m/internal/model"
	"errors"
)

type CandidateRepository struct {
	db *sql.DB
}

func NewCandidateRepository(db *sql.DB) *CandidateRepository {
	return &CandidateRepository{db: db}
}

func(r *CandidateRepository) Create(candidate *model.Candidate) (returnErr error) {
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
		`INSERT INTO candidates (user_id, fullname, phone, phone2, address, birth_date) Values (?, ?, ?, ?, ?, ?)`,
		candidate.UserID,
		candidate.Fullname,
		candidate.Phone,
		candidate.Phone2,
		candidate.Address,
		candidate.BirthDate,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()

	candidate.ID = uint(id)
	if err != nil {
		return err
	}

	if err := tx.QueryRow(`SELECT created_at FROM candidates WHERE id = ?`, candidate.ID).Scan(&candidate.CreatedAt); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *CandidateRepository) GetByID(id uint) (*model.Candidate, error)  {
	var candidate model.Candidate
	err := r.db.QueryRow(
		`SELECT id, user_id, fullname, phone, phone2, address, birth_date, created_at FROM candidates WHERE id = ? AND deleted_at IS NULL`, id,
	).Scan(
		&candidate.ID,
		&candidate.UserID,
		&candidate.Fullname,
		&candidate.Phone,
		&candidate.Phone2,
		&candidate.Address,
		&candidate.BirthDate,
		&candidate.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &candidate, nil
}

func (r *CandidateRepository) UpdateCandidate(candidate *model.Candidate) (bool, error)  {
	res, err := r.db.Exec(
		`UPDATE candidates
		SET fullname = ?, phone = ?, phone2 = ?, address = ?, birth_date = ? WHERE id = ? AND deleted_at IS NULL`,
		candidate.Fullname,
		candidate.Phone,
		candidate.Phone2,
		candidate.Address,
		candidate.BirthDate,
		candidate.ID,
	)
	if err != nil {
		return false, err
	}
	count, err := res.RowsAffected()
	if count > 0 {
		return true, nil
	}

	var exists bool
	if err := r.db.QueryRow(`SELECT EXSISTS (SELECT 1 FROM candidates WHERE id = ?)`, candidate.ID).Scan(exists); err != nil {
		return false, nil
	}
	return exists, nil
}

func (r *CandidateRepository) Delete(id uint) (bool, error) {
	res, err := r.db.Exec(`UPDATE candidates SET deleted_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL`,id)
	if err != nil {
		return false, nil
	}
	count, err := res.RowsAffected()
	return count > 0, err
}