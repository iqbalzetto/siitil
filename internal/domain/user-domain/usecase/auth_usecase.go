package usecase

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"go-microservice-template/internal/domain/user-domain/dto"
	"go-microservice-template/internal/domain/user-domain/entity"
	"go-microservice-template/internal/domain/user-domain/repository"
	"go-microservice-template/pkg/auth"
	"go-microservice-template/pkg/config"
)

type AuthUsecase struct {
	userRepo   repository.UserRepo
	jwtService *auth.JWTService
	jwtConfig  *config.JWTConfig
}

func NewAuthUsecase(
	userRepo repository.UserRepo,
	jwtConfig *config.JWTConfig,
) *AuthUsecase {
	jwtService := auth.NewJWTService(jwtConfig)
	return &AuthUsecase{
		userRepo:   userRepo,
		jwtService: jwtService,
		jwtConfig:  jwtConfig,
	}
}

// Login authenticates a user and returns JWT tokens
func (a *AuthUsecase) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error) {
	// Get user by username or email
	user, err := a.userRepo.GetUserByUsernameOrEmail(req.Username)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("invalid credentials")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Check if user is active
	if !user.IsActive {
		return nil, fmt.Errorf("account is deactivated")
	}

	// Verify password
	if !auth.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Generate token pair
	tokenPair, err := a.jwtService.GenerateTokenPair(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// Store refresh token in database
	refreshToken := entity.RefreshToken{
		UserID:    user.ID,
		Token:     tokenPair.RefreshToken,
		ExpiresAt: time.Now().Add(a.jwtConfig.GetRefreshDuration()),
	}
	
	_, err = a.userRepo.CreateRefreshToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	// Update last login timestamp
	if err := a.userRepo.UpdateLastLogin(user.ID); err != nil {
		// Log error but don't fail the login
		fmt.Printf("Failed to update last login for user %d: %v\n", user.ID, err)
	}

	// Convert user to response format
	userResponse := dto.UserResponse{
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
		userResponse.UpdatedAt = &updatedAt
	}
	if user.LastLogin != nil {
		lastLogin := user.LastLogin.Format("2006-01-02T15:04:05Z07:00")
		userResponse.LastLogin = &lastLogin
	}

	return &dto.LoginResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
		User:         userResponse,
	}, nil
}

// RefreshToken generates new tokens using a valid refresh token
func (a *AuthUsecase) RefreshToken(ctx context.Context, req dto.RefreshTokenRequest) (*dto.RefreshTokenResponse, error) {
	// Validate refresh token
	claims, err := a.jwtService.ValidateToken(req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token")
	}

	// Check if refresh token exists in database and is not revoked
	_, err = a.userRepo.GetRefreshToken(req.RefreshToken)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("refresh token not found or expired")
		}
		return nil, fmt.Errorf("failed to validate refresh token: %w", err)
	}

	// Get user
	user, err := a.userRepo.GetUserByID(claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// Check if user is still active
	if !user.IsActive {
		return nil, fmt.Errorf("account is deactivated")
	}

	// Generate new token pair
	tokenPair, err := a.jwtService.GenerateTokenPair(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// Revoke old refresh token
	if err := a.userRepo.RevokeRefreshToken(req.RefreshToken); err != nil {
		fmt.Printf("Failed to revoke old refresh token: %v\n", err)
	}

	// Store new refresh token
	newRefreshToken := entity.RefreshToken{
		UserID:    user.ID,
		Token:     tokenPair.RefreshToken,
		ExpiresAt: time.Now().Add(a.jwtConfig.GetRefreshDuration()),
	}
	
	_, err = a.userRepo.CreateRefreshToken(newRefreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return &dto.RefreshTokenResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
	}, nil
}

// Logout revokes the user's refresh tokens
func (a *AuthUsecase) Logout(ctx context.Context, userID int, refreshToken string) error {
	// Revoke the specific refresh token if provided
	if refreshToken != "" {
		if err := a.userRepo.RevokeRefreshToken(refreshToken); err != nil {
			fmt.Printf("Failed to revoke refresh token: %v\n", err)
		}
	}

	// Optionally revoke all refresh tokens for the user (for complete logout)
	if err := a.userRepo.RevokeAllUserRefreshTokens(userID); err != nil {
		return fmt.Errorf("failed to revoke user tokens: %w", err)
	}

	return nil
}

// GetCurrentUser returns the current user information
func (a *AuthUsecase) GetCurrentUser(ctx context.Context, userID int) (*dto.UserResponse, error) {
	user, err := a.userRepo.GetUserByID(userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Convert to response format
	userResponse := dto.UserResponse{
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
		userResponse.UpdatedAt = &updatedAt
	}
	if user.LastLogin != nil {
		lastLogin := user.LastLogin.Format("2006-01-02T15:04:05Z07:00")
		userResponse.LastLogin = &lastLogin
	}

	return &userResponse, nil
}

// UpdateProfile updates the current user's profile information
func (a *AuthUsecase) UpdateProfile(ctx context.Context, userID int, req dto.UpdateProfileRequest) (*dto.UserResponse, error) {
	// Get existing user
	existingUser, err := a.userRepo.GetUserByID(userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Update fields if provided
	if req.Username != nil {
		existingUser.Username = *req.Username
	}
	if req.Email != nil {
		existingUser.Email = *req.Email
	}
	if req.FullName != nil {
		existingUser.FullName = *req.FullName
	}
	if req.Position != nil {
		existingUser.Position = req.Position
	}

	// Update user in database
	updatedUser, err := a.userRepo.UpdateUser(userID, *existingUser)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	// Convert to response format
	userResponse := dto.UserResponse{
		ID:        updatedUser.ID,
		Username:  updatedUser.Username,
		Email:     updatedUser.Email,
		FullName:  updatedUser.FullName,
		Position:  updatedUser.Position,
		Role:      updatedUser.Role,
		IsActive:  updatedUser.IsActive,
		CreatedAt: updatedUser.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if updatedUser.UpdatedAt != nil {
		updatedAt := updatedUser.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
		userResponse.UpdatedAt = &updatedAt
	}
	if updatedUser.LastLogin != nil {
		lastLogin := updatedUser.LastLogin.Format("2006-01-02T15:04:05Z07:00")
		userResponse.LastLogin = &lastLogin
	}

	return &userResponse, nil
}

// ChangePassword changes the current user's password
func (a *AuthUsecase) ChangePassword(ctx context.Context, userID int, req dto.ChangePasswordRequest) error {
	// Get user
	user, err := a.userRepo.GetUserByID(userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// Verify current password
	if !auth.CheckPasswordHash(req.CurrentPassword, user.PasswordHash) {
		return fmt.Errorf("current password is incorrect")
	}

	// Validate new password strength
	if err := auth.ValidatePasswordStrength(req.NewPassword); err != nil {
		return fmt.Errorf("password validation failed: %w", err)
	}

	// Hash new password
	hashedPassword, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update password
	user.PasswordHash = hashedPassword
	_, err = a.userRepo.UpdateUser(userID, *user)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Revoke all refresh tokens to force re-login
	if err := a.userRepo.RevokeAllUserRefreshTokens(userID); err != nil {
		fmt.Printf("Failed to revoke user tokens after password change: %v\n", err)
	}

	return nil
}

// ValidateToken validates a JWT token and returns the claims
func (a *AuthUsecase) ValidateToken(ctx context.Context, tokenString string) (*auth.JWTClaims, error) {
	return a.jwtService.ValidateToken(tokenString)
}