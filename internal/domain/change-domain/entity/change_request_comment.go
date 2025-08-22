package entity

import "time"

type ChangeRequestComment struct {
	ID              int       `json:"id" db:"id"`
	ChangeRequestID int       `json:"change_request_id" db:"change_request_id"`
	UserID          int       `json:"user_id" db:"user_id"`
	Message         string    `json:"message" db:"message"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}
