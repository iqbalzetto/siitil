package httpclient

import (
	"context"
	"fmt"
	"time"
)

// UserClient provides HTTP client functionality for user domain operations
type UserClient struct {
	client *DomainClient
}

// NewUserClient creates a new user domain HTTP client
func NewUserClient(baseURL string) *UserClient {
	return &UserClient{
		client: NewDomainClient(baseURL, 30*time.Second),
	}
}

// UserInfo represents basic user information for cross-domain communication
type UserInfo struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
	IsActive bool   `json:"is_active"`
}

// UserValidationRequest represents a request to validate user existence
type UserValidationRequest struct {
	UserID int `json:"user_id"`
}

// UserValidationResponse represents the response from user validation
type UserValidationResponse struct {
	Valid bool     `json:"valid"`
	User  UserInfo `json:"user,omitempty"`
}

// GetUserByID retrieves user information by ID
func (c *UserClient) GetUserByID(ctx context.Context, userID int) (*UserInfo, error) {
	endpoint := fmt.Sprintf("/v1/users/%d", userID)
	
	var user UserInfo
	if err := c.client.Get(ctx, endpoint, &user); err != nil {
		return nil, fmt.Errorf("failed to get user by ID %d: %w", userID, err)
	}
	
	return &user, nil
}

// ValidateUser checks if a user exists and is active
func (c *UserClient) ValidateUser(ctx context.Context, userID int) (*UserValidationResponse, error) {
	user, err := c.GetUserByID(ctx, userID)
	if err != nil {
		return &UserValidationResponse{Valid: false}, nil
	}
	
	return &UserValidationResponse{
		Valid: user.IsActive,
		User:  *user,
	}, nil
}

// GetUsersByIDs retrieves multiple users by their IDs
func (c *UserClient) GetUsersByIDs(ctx context.Context, userIDs []int) ([]UserInfo, error) {
	// For simplicity, we'll make individual calls
	// In a real implementation, you might want a batch endpoint
	var users []UserInfo
	
	for _, userID := range userIDs {
		user, err := c.GetUserByID(ctx, userID)
		if err != nil {
			// Log error but continue with other users
			continue
		}
		users = append(users, *user)
	}
	
	return users, nil
}

// ValidateUsers checks if multiple users exist and are active
func (c *UserClient) ValidateUsers(ctx context.Context, userIDs []int) (map[int]bool, error) {
	result := make(map[int]bool)
	
	for _, userID := range userIDs {
		validation, err := c.ValidateUser(ctx, userID)
		if err != nil {
			result[userID] = false
			continue
		}
		result[userID] = validation.Valid
	}
	
	return result, nil
}