package httpclient

import (
	"context"
	"fmt"
	"time"
)

// NotificationClient provides HTTP client functionality for notification domain operations
type NotificationClient struct {
	client *DomainClient
}

// NewNotificationClient creates a new notification domain HTTP client
func NewNotificationClient(baseURL string) *NotificationClient {
	return &NotificationClient{
		client: NewDomainClient(baseURL, 30*time.Second),
	}
}

// NotificationRequest represents a request to create a notification
type NotificationRequest struct {
	UserID  int    `json:"user_id"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

// NotificationResponse represents a notification response
type NotificationResponse struct {
	ID      int    `json:"id"`
	UserID  int    `json:"user_id"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

// CreateNotification creates a new notification for a user
func (c *NotificationClient) CreateNotification(ctx context.Context, req NotificationRequest) (*NotificationResponse, error) {
	endpoint := "/v1/notifications"
	
	var notification NotificationResponse
	if err := c.client.Post(ctx, endpoint, req, &notification); err != nil {
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}
	
	return &notification, nil
}

// CreateChangeRequestNotification creates a notification for change request events
func (c *NotificationClient) CreateChangeRequestNotification(ctx context.Context, userID int, changeRequestID int, action string) error {
	message := fmt.Sprintf("Change request #%d has been %s", changeRequestID, action)
	
	req := NotificationRequest{
		UserID:  userID,
		Message: message,
		Type:    "change_request",
	}
	
	_, err := c.CreateNotification(ctx, req)
	return err
}

// CreateServiceNotification creates a notification for service events
func (c *NotificationClient) CreateServiceNotification(ctx context.Context, userID int, serviceID int, action string) error {
	message := fmt.Sprintf("Service #%d has been %s", serviceID, action)
	
	req := NotificationRequest{
		UserID:  userID,
		Message: message,
		Type:    "service",
	}
	
	_, err := c.CreateNotification(ctx, req)
	return err
}

// NotifyMultipleUsers creates notifications for multiple users
func (c *NotificationClient) NotifyMultipleUsers(ctx context.Context, userIDs []int, message, notificationType string) error {
	for _, userID := range userIDs {
		req := NotificationRequest{
			UserID:  userID,
			Message: message,
			Type:    notificationType,
		}
		
		if _, err := c.CreateNotification(ctx, req); err != nil {
			// Log error but continue with other users
			fmt.Printf("Failed to create notification for user %d: %v\n", userID, err)
		}
	}
	
	return nil
}