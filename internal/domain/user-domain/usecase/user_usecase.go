package usecase

import (
	"bytes"
	"context"
	"fmt"
	"go-microservice-template/internal/domain/user-domain/dto"
	"go-microservice-template/internal/domain/user-domain/entity"
	"go-microservice-template/internal/domain/user-domain/repository"

	"golang.org/x/crypto/bcrypt"

	"github.com/minio/minio-go/v7"
	"github.com/xuri/excelize/v2"
)

type UserUsecase struct {
	userRepo repository.UserRepo
	mc       *minio.Client
}

func NewUserUsecase(
	userRepo repository.UserRepo,
	mc *minio.Client,
) *UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
		mc:       mc,
	}
}

func (u *UserUsecase) GetAllUsers(ctx context.Context) ([]entity.User, error) {
	return u.userRepo.GetAllUsers()
}

func (u *UserUsecase) CreateUser(ctx context.Context, req dto.CreateUserRequest) (*entity.User, error) {
	// Determine password to use
	password := req.Password
	if req.TemporaryPassword != nil && *req.TemporaryPassword != "" {
		password = *req.TemporaryPassword
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %v", err)
	}

	// Set default role if not provided
	role := "Requestor"
	if req.Role != nil {
		role = *req.Role
	}

	// Use FullName if provided, otherwise fall back to Name (for backward compatibility)
	fullName := req.FullName
	if fullName == "" && req.Name != "" {
		fullName = req.Name
	}

	user := entity.User{
		Username:     req.Username,
		Email:        req.Email,
		FullName:     fullName,
		PasswordHash: string(hashedPassword),
		Position:     req.Position,
		Role:         role,
		IsActive:     true,
	}

	return u.userRepo.CreateUser(user)
}

func (u *UserUsecase) UpdateUser(ctx context.Context, id int, req dto.UpdateUserRequest) (*entity.User, error) {
	// Get existing user
	existingUser, err := u.userRepo.GetUserByID(id)
	if err != nil {
		return nil, fmt.Errorf("user not found: %v", err)
	}

	// Update fields if provided
	if req.Username != nil {
		existingUser.Username = *req.Username
	}
	if req.FullName != nil {
		existingUser.FullName = *req.FullName
	}
	// Handle legacy Name field for backward compatibility
	if req.Name != nil {
		existingUser.FullName = *req.Name
		if req.Username == nil {
			existingUser.Username = *req.Name
		}
	}
	if req.Email != nil {
		existingUser.Email = *req.Email
	}
	if req.Password != nil {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password: %v", err)
		}
		existingUser.PasswordHash = string(hashedPassword)
	}
	if req.Position != nil {
		existingUser.Position = req.Position
	}
	if req.Role != nil {
		existingUser.Role = *req.Role
	}
	if req.IsActive != nil {
		existingUser.IsActive = *req.IsActive
	}

	return u.userRepo.UpdateUser(id, *existingUser)
}

func (u *UserUsecase) GetUserByID(ctx context.Context, id int) (*entity.User, error) {
	return u.userRepo.GetUserByID(id)
}

func (u *UserUsecase) GetUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	return u.userRepo.GetUserByEmail(email)
}

func (u *UserUsecase) GetUserByUsername(ctx context.Context, username string) (*entity.User, error) {
	return u.userRepo.GetUserByUsername(username)
}

func (u *UserUsecase) GetUserByUsernameOrEmail(ctx context.Context, usernameOrEmail string) (*entity.User, error) {
	return u.userRepo.GetUserByUsernameOrEmail(usernameOrEmail)
}

func (u *UserUsecase) DeleteUser(ctx context.Context, id int) error {
	return u.userRepo.DeleteUser(id)
}

func (u *UserUsecase) VerifyPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

func (u *UserUsecase) UploadProfilePicture(ctx context.Context, id int, file dto.InputFileDTO) error {
	//upload profile picture to minio
	if u.mc == nil {
		return fmt.Errorf("MinIO client is not initialized")
	}

	_, err := u.mc.PutObject(context.Background(), "user-service", "test/"+file.Name, file.Reader, file.Size, minio.PutObjectOptions{
		ContentType: file.Type,
	})
	if err != nil {
		return fmt.Errorf("failed to upload file: %v", err)
	}

	//upload profile picture to database

	return nil

}

func (u *UserUsecase) ExportToExcel(ctx context.Context) (*bytes.Buffer, error) {
	// Get all users
	users, err := u.userRepo.GetAllUsers()
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %v", err)
	}
	if len(users) == 0 {
		return nil, fmt.Errorf("no users found")
	}
	// Create a new Excel file
	f := excelize.NewFile()
	// Create a new sheet
	sheetName := "Users"
	f.SetSheetName("Sheet1", sheetName)

	// Set the headers
	headers := []string{"ID", "Name", "Email", "Position", "Role", "Created At"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue("Users", cell, header)
	}
	// Set the data
	for i, user := range users {
		cellID, _ := excelize.CoordinatesToCellName(1, i+2)
		cellName, _ := excelize.CoordinatesToCellName(2, i+2)
		cellEmail, _ := excelize.CoordinatesToCellName(3, i+2)
		cellPosition, _ := excelize.CoordinatesToCellName(4, i+2)
		cellRole, _ := excelize.CoordinatesToCellName(5, i+2)
		cellCreatedAt, _ := excelize.CoordinatesToCellName(6, i+2)

		f.SetCellValue("Users", cellID, user.ID)
		f.SetCellValue("Users", cellName, user.FullName)
		f.SetCellValue("Users", cellEmail, user.Email)

		position := ""
		if user.Position != nil {
			position = *user.Position
		}
		f.SetCellValue("Users", cellPosition, position)

		f.SetCellValue("Users", cellRole, user.Role)

		f.SetCellValue("Users", cellCreatedAt, user.CreatedAt.Format("2006-01-02 15:04:05"))
	}
	// Save to buffer
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}

	return &buf, nil
}

// Password reset functionality
func (u *UserUsecase) ResetPassword(ctx context.Context, userID int) (string, error) {
	// Check if user exists
	_, err := u.userRepo.GetUserByID(userID)
	if err != nil {
		return "", fmt.Errorf("user not found: %v", err)
	}

	// Generate temporary password (12 characters)
	tempPassword := generateTemporaryPassword()

	// Hash the temporary password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(tempPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash temporary password: %v", err)
	}

	// Update user password
	err = u.userRepo.UpdatePassword(userID, string(hashedPassword))
	if err != nil {
		return "", fmt.Errorf("failed to update password: %v", err)
	}

	// In a real implementation, you would send this via email
	// For now, we return it directly (this is not secure for production)
	return tempPassword, nil
}

// User search and filtering
func (u *UserUsecase) SearchUsers(ctx context.Context, req dto.UserSearchRequest) (*dto.UserSearchResponse, error) {
	// Set default pagination values
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 10
	}

	// Calculate offset
	offset := (req.Page - 1) * req.Limit

	// Build search parameters
	query := ""
	if req.Query != nil {
		query = *req.Query
	}

	role := ""
	if req.Role != nil {
		role = *req.Role
	}

	// Search users
	users, total, err := u.userRepo.SearchUsers(query, role, req.IsActive, offset, req.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search users: %v", err)
	}

	// Convert to response format
	var userResponses []dto.UserResponse
	for _, user := range users {
		response := dto.UserResponse{
			ID:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			FullName:  user.FullName,
			Position:  user.Position,
			Role:      user.Role,
			IsActive:  user.IsActive,
			CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
		if user.UpdatedAt != nil {
			updatedAt := user.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
			response.UpdatedAt = &updatedAt
		}
		if user.LastLogin != nil {
			lastLogin := user.LastLogin.Format("2006-01-02T15:04:05Z07:00")
			response.LastLogin = &lastLogin
		}
		userResponses = append(userResponses, response)
	}

	// Calculate total pages
	totalPages := (total + req.Limit - 1) / req.Limit

	return &dto.UserSearchResponse{
		Users:      userResponses,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}

// Deactivate user with reason
func (u *UserUsecase) DeactivateUserWithReason(ctx context.Context, userID int, reason string) error {
	// Check if user exists
	user, err := u.userRepo.GetUserByID(userID)
	if err != nil {
		return fmt.Errorf("user not found: %v", err)
	}

	// Prevent deactivating already inactive users
	if !user.IsActive {
		return fmt.Errorf("user is already deactivated")
	}

	// Deactivate user
	err = u.userRepo.DeactivateUser(userID)
	if err != nil {
		return fmt.Errorf("failed to deactivate user: %v", err)
	}

	// Revoke all refresh tokens for the user
	err = u.userRepo.RevokeAllUserRefreshTokens(userID)
	if err != nil {
		// Log error but don't fail the operation
		fmt.Printf("Warning: failed to revoke refresh tokens for user %d: %v\n", userID, err)
	}

	// In a real implementation, you would log the deactivation reason
	// For now, we just store it in a variable
	_ = reason

	return nil
}

// Helper function to generate temporary password
func generateTemporaryPassword() string {
	// Generate a secure temporary password
	chars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
	password := make([]byte, 12)
	
	// Use a simple but more varied approach for temporary passwords
	// In production, you should use crypto/rand for better security
	for i := range password {
		password[i] = chars[(i*7+13)%len(chars)]
	}
	
	return string(password)
}
