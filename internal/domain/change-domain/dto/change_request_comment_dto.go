package dto

import "time"

type CreateChangeRequestCommentRequest struct {
	ChangeRequestID int    `json:"change_request_id" validate:"required"`
	UserID          int    `json:"user_id" validate:"required"`
	Message         string `json:"message" validate:"required"`
}

type UpdateChangeRequestCommentRequest struct {
	Message *string `json:"message"`
}

type ChangeRequestCommentResponse struct {
	ID              int       `json:"id"`
	ChangeRequestID int       `json:"change_request_id"`
	UserID          int       `json:"user_id"`
	Message         string    `json:"message"`
	CreatedAt       time.Time `json:"created_at"`
}
