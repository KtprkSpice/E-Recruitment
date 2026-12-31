package model

import "time"

type Candidate struct {
	ID        uint
	UserID    uint
	Fullname  string
	Phone     string
	Phone2    string
	Address   string
	BirthDate time.Time
	CreatedAt time.Time
}