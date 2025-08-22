package handler

import (
	"os"
	"strconv"

	"go-microservice-template/internal/domain/user-domain/dto"
	"go-microservice-template/internal/domain/user-domain/usecase"
	"go-microservice-template/pkg/auth"
	debugMiddleware "go-microservice-template/pkg/middleware"
	res "go-microservice-template/pkg/response"

	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	authUsecase *usecase.AuthUsecase
	debugConfig debugMiddleware.DebugConfig
}

func NewAuthHandler(authUsecase *usecase.AuthUsecase) *AuthHandler {
	// Initialize debug config from environment
	debugMode := false
	if debugEnv := os.Getenv("DEBUG_MODE"); debugEnv == "true" {
		debugMode = true
	}
	
	return &AuthHandler{
		authUsecase: authUsecase,
		debugConfig: debugMiddleware.DebugConfig{Enabled: debugMode},
	}
}

// Login handles user authentication
func (h *AuthHandler) Login(c echo.Context) error {
	debugMiddleware.APIDebugLog(h.debugConfig, "Login attempt started", "IP:", c.RealIP())
	
	var req dto.LoginRequest
	if err := c.Bind(&req); err != nil {
		debugMiddleware.APIDebugLog(h.debugConfig, "Login failed - invalid request format", "error:", err.Error())
		return res.JSON(c, res.StatusBadRequest, dto.AuthErrorResponse{
			Error: "Invalid request format",
			Code:  "INVALID_REQUEST",
		})
	}

	// Validate request
	if req.Username == "" || req.Password == "" {
		debugMiddleware.APIDebugLog(h.debugConfig, "Login failed - missing credentials", "username:", req.Username)
		return res.JSON(c, res.StatusBadRequest, dto.AuthErrorResponse{
			Error: "Username and password are required",
			Code:  "MISSING_CREDENTIALS",
		})
	}

	debugMiddleware.APIDebugLog(h.debugConfig, "Attempting authentication", "username:", req.Username)
	
	response, err := h.authUsecase.Login(c.Request().Context(), req)
	if err != nil {
		debugMiddleware.APIErrorLog(h.debugConfig, "Login authentication failed", err, "username:", req.Username, "ip:", c.RealIP())
		// Don't expose internal errors
		return res.JSON(c, res.StatusUnauthorized, dto.AuthErrorResponse{
			Error: "Invalid credentials",
			Code:  "AUTHENTICATION_FAILED",
		})
	}

	debugMiddleware.APIDebugLog(h.debugConfig, "Login successful", "username:", req.Username)
	return res.JSON(c, res.StatusOK, response)
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(c echo.Context) error {
	debugMiddleware.APIDebugLog(h.debugConfig, "Token refresh attempt started", "IP:", c.RealIP())
	
	var req dto.RefreshTokenRequest
	if err := c.Bind(&req); err != nil {
		debugMiddleware.APIDebugLog(h.debugConfig, "Token refresh failed - invalid request format", "error:", err.Error())
		return res.JSON(c, res.StatusBadRequest, dto.AuthErrorResponse{
			Error: "Invalid request format",
			Code:  "INVALID_REQUEST",
		})
	}

	if req.RefreshToken == "" {
		debugMiddleware.APIDebugLog(h.debugConfig, "Token refresh failed - missing refresh token")
		return res.JSON(c, res.StatusBadRequest, dto.AuthErrorResponse{
			Error: "Refresh token is required",
			Code:  "MISSING_REFRESH_TOKEN",
		})
	}

	debugMiddleware.APIDebugLog(h.debugConfig, "Processing token refresh", "token_length:", len(req.RefreshToken))
	
	response, err := h.authUsecase.RefreshToken(c.Request().Context(), req)
	if err != nil {
		debugMiddleware.APIErrorLog(h.debugConfig, "Token refresh failed", err, "token_length:", len(req.RefreshToken), "ip:", c.RealIP())
		return res.JSON(c, res.StatusUnauthorized, dto.AuthErrorResponse{
			Error: "Invalid or expired refresh token",
			Code:  "INVALID_REFRESH_TOKEN",
		})
	}

	debugMiddleware.APIDebugLog(h.debugConfig, "Token refresh successful")
	return res.JSON(c, res.StatusOK, response)
}

// Logout handles user logout
func (h *AuthHandler) Logout(c echo.Context) error {
	// Get user ID from context (set by auth middleware)
	userID, ok := c.Get("user_id").(int)
	if !ok {
		return res.JSON(c, res.StatusUnauthorized, dto.AuthErrorResponse{
			Error: "Authentication required",
			Code:  "AUTHENTICATION_REQUIRED",
		})
	}

	// Get refresh token from request body (optional)
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	c.Bind(&req) // Ignore errors as refresh token is optional

	err := h.authUsecase.Logout(c.Request().Context(), userID, req.RefreshToken)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, dto.AuthErrorResponse{
			Error: "Failed to logout",
			Code:  "LOGOUT_FAILED",
		})
	}

	return res.JSON(c, res.StatusOK, map[string]string{
		"message": "Logged out successfully",
	})
}

// GetCurrentUser returns the current authenticated user's information
func (h *AuthHandler) GetCurrentUser(c echo.Context) error {
	// Get user ID from context (set by auth middleware)
	userID, ok := c.Get("user_id").(int)
	if !ok {
		return res.JSON(c, res.StatusUnauthorized, dto.AuthErrorResponse{
			Error: "Authentication required",
			Code:  "AUTHENTICATION_REQUIRED",
		})
	}

	user, err := h.authUsecase.GetCurrentUser(c.Request().Context(), userID)
	if err != nil {
		return res.JSON(c, res.StatusNotFound, dto.AuthErrorResponse{
			Error: "User not found",
			Code:  "USER_NOT_FOUND",
		})
	}

	return res.JSON(c, res.StatusOK, user)
}

// UpdateProfile updates the current user's profile
func (h *AuthHandler) UpdateProfile(c echo.Context) error {
	// Get user ID from context (set by auth middleware)
	userID, ok := c.Get("user_id").(int)
	if !ok {
		return res.JSON(c, res.StatusUnauthorized, dto.AuthErrorResponse{
			Error: "Authentication required",
			Code:  "AUTHENTICATION_REQUIRED",
		})
	}

	var req dto.UpdateProfileRequest
	if err := c.Bind(&req); err != nil {
		return res.JSON(c, res.StatusBadRequest, dto.AuthErrorResponse{
			Error: "Invalid request format",
			Code:  "INVALID_REQUEST",
		})
	}

	user, err := h.authUsecase.UpdateProfile(c.Request().Context(), userID, req)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, dto.AuthErrorResponse{
			Error: "Failed to update profile",
			Code:  "UPDATE_FAILED",
			Details: err.Error(),
		})
	}

	return res.JSON(c, res.StatusOK, map[string]interface{}{
		"message": "Profile updated successfully",
		"user":    user,
	})
}

// ChangePassword changes the current user's password
func (h *AuthHandler) ChangePassword(c echo.Context) error {
	// Get user ID from context (set by auth middleware)
	userID, ok := c.Get("user_id").(int)
	if !ok {
		return res.JSON(c, res.StatusUnauthorized, dto.AuthErrorResponse{
			Error: "Authentication required",
			Code:  "AUTHENTICATION_REQUIRED",
		})
	}

	var req dto.ChangePasswordRequest
	if err := c.Bind(&req); err != nil {
		return res.JSON(c, res.StatusBadRequest, dto.AuthErrorResponse{
			Error: "Invalid request format",
			Code:  "INVALID_REQUEST",
		})
	}

	if req.CurrentPassword == "" || req.NewPassword == "" {
		return res.JSON(c, res.StatusBadRequest, dto.AuthErrorResponse{
			Error: "Current password and new password are required",
			Code:  "MISSING_PASSWORDS",
		})
	}

	err := h.authUsecase.ChangePassword(c.Request().Context(), userID, req)
	if err != nil {
		if err.Error() == "current password is incorrect" {
			return res.JSON(c, res.StatusBadRequest, dto.AuthErrorResponse{
				Error: "Current password is incorrect",
				Code:  "INVALID_CURRENT_PASSWORD",
			})
		}
		return res.JSON(c, res.StatusBadRequest, dto.AuthErrorResponse{
			Error: err.Error(),
			Code:  "PASSWORD_CHANGE_FAILED",
		})
	}

	return res.JSON(c, res.StatusOK, map[string]string{
		"message": "Password changed successfully",
	})
}

// ResetPassword resets a user's password (admin only)
func (h *AuthHandler) ResetPassword(c echo.Context) error {
	// Get current user role from context (set by auth middleware)
	userRole, ok := c.Get("user_role").(string)
	if !ok || (userRole != "Administrator" && userRole != "Management") {
		return res.JSON(c, res.StatusForbidden, dto.AuthErrorResponse{
			Error: "Insufficient permissions",
			Code:  "INSUFFICIENT_PERMISSIONS",
		})
	}

	// Get user ID from URL parameter
	userIDStr := c.Param("id")
	_, err := strconv.Atoi(userIDStr)
	if err != nil {
		return res.JSON(c, res.StatusBadRequest, dto.AuthErrorResponse{
			Error: "Invalid user ID",
			Code:  "INVALID_USER_ID",
		})
	}

	// Generate temporary password
	tempPassword, err := auth.GenerateRandomPassword(12)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, dto.AuthErrorResponse{
			Error: "Failed to generate temporary password",
			Code:  "PASSWORD_GENERATION_FAILED",
		})
	}

	// Hash the temporary password (for future use)
	_, err = auth.HashPassword(tempPassword)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, dto.AuthErrorResponse{
			Error: "Failed to process password",
			Code:  "PASSWORD_PROCESSING_FAILED",
		})
	}

	// Update user's password (this would need to be implemented in the usecase)
	// For now, we'll return the temporary password
	// TODO: Implement password reset in usecase

	return res.JSON(c, res.StatusOK, dto.ResetPasswordResponse{
		TemporaryPassword: tempPassword,
		Message:           "Temporary password generated successfully",
	})
}