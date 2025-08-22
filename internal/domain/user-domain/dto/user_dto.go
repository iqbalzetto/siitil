package dto

type CreateUserRequest struct {
	Username          string  `json:"username" validate:"required,min=3,max=50"`
	Email             string  `json:"email" validate:"required,email"`
	FullName          string  `json:"full_name" validate:"required,min=2,max=100"`
	Password          string  `json:"password" validate:"required,min=8"`
	Position          *string `json:"position"`
	Role              *string `json:"role" validate:"omitempty,oneof=Requestor 'Product Manager' Management Administrator"`
	TemporaryPassword *string `json:"temporary_password,omitempty"`
	// Legacy field for backward compatibility
	Name string `json:"name,omitempty"`
}

type UpdateUserRequest struct {
	Username *string `json:"username,omitempty" validate:"omitempty,min=3,max=50"`
	Email    *string `json:"email,omitempty" validate:"omitempty,email"`
	FullName *string `json:"full_name,omitempty" validate:"omitempty,min=2,max=100"`
	Password *string `json:"password,omitempty" validate:"omitempty,min=8"`
	Position *string `json:"position"`
	Role     *string `json:"role,omitempty" validate:"omitempty,oneof=Requestor 'Product Manager' Management Administrator"`
	IsActive *bool   `json:"is_active,omitempty"`
	// Legacy field for backward compatibility
	Name *string `json:"name,omitempty"`
}

type UserResponse struct {
	ID        int     `json:"id"`
	Username  string  `json:"username"`
	Email     string  `json:"email"`
	FullName  string  `json:"full_name"`
	Position  *string `json:"position"`
	Role      string  `json:"role"`
	IsActive  bool    `json:"is_active"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt *string `json:"updated_at"`
	LastLogin *string `json:"last_login"`
}

// User search and filtering DTOs
type UserSearchRequest struct {
	Query    *string `json:"query,omitempty"`
	Role     *string `json:"role,omitempty" validate:"omitempty,oneof=Requestor 'Product Manager' Management Administrator"`
	IsActive *bool   `json:"is_active,omitempty"`
	Page     int     `json:"page" validate:"min=1"`
	Limit    int     `json:"limit" validate:"min=1,max=100"`
}

type UserSearchResponse struct {
	Users      []UserResponse `json:"users"`
	Total      int           `json:"total"`
	Page       int           `json:"page"`
	Limit      int           `json:"limit"`
	TotalPages int           `json:"total_pages"`
}

// Deactivate user request
type DeactivateUserRequest struct {
	Reason *string `json:"reason,omitempty"`
}

// Authentication DTOs moved to auth_dto.go
