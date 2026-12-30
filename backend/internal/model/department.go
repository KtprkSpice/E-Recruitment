package model

import "time"

type Department struct {
	ID          uint      `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	ManagerID   uint      `json:"manager_id"`
	CreatedAt   time.Time `json:"created_at"`
}
