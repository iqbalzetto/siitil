package dto

type CreateNotificationRequest struct {
	Message string `json:"message" validate:"required"`
	Type    string `json:"type" validate:"required"`
	UserID  int    `json:"user_id" validate:"required"`
}

type UpdateNotificationRequest struct {
	Message *string `json:"message"`
	Type    *string `json:"type"`
	UserID  *int    `json:"user_id"`
}

type NotificationResponse struct {
	ID        int    `json:"id"`
	Message   string `json:"message"`
	Type      string `json:"type"`
	CreatedAt string `json:"created_at"`
	UserID    int    `json:"user_id"`
}

type GetNotificationsByUserRequest struct {
	UserID int `json:"user_id" validate:"required"`
}
