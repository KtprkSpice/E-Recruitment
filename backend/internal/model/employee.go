package model

import "time"

type Employee struct {
	ID        uint
	Fullname  string
	Phone     string
	Phone2    string
	Address   string
	BirthDate time.Time
	UserID uint
	DepartmentID uint
	PositionID uint
	CreatedAt time.Time
}