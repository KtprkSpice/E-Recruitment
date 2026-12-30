package model

import "time"

type Position struct {
	ID           uint
	DepartmentID uint
	Code         string
	Name         string
	Description  string
	CreatedAt    time.Time
}