package dto

import (
	"go-microservice-template/internal/domain/notification-domain/entity"
	"go-microservice-template/pkg/httpclient"
)

// Extended DTOs for notifications with additional functionality

// NotificationsWithUserDetailsResponse represents notifications with user details
type NotificationsWithUserDetailsResponse struct {
	Notifications []entity.Notification `json:"notifications"`
	UserDetails   *httpclient.UserInfo  `json:"user_details"`
}

// BulkNotificationRequest represents a request to create notifications for multiple users
type BulkNotificationRequest struct {
	UserIDs []int  `json:"user_ids" validate:"required"`
	Message string `json:"message" validate:"required"`
	Type    string `json:"type"`
}

// SystemNotificationRequest represents a request to create a system-wide notification
type SystemNotificationRequest struct {
	Message string `json:"message" validate:"required"`
	Type    string `json:"type"`
}