package entity

import "time"

type Notification struct {
	ID        int       `json:"id" db:"id"`
	Message   string    `json:"message" db:"message"`
	Type      string    `json:"type" db:"type"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UserID    int       `json:"user_id" db:"user_id"`
}
