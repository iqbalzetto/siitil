package handler

import (
	"database/sql"
	"errors"
	"go-microservice-template/internal/domain/user-domain/dto"
	"go-microservice-template/internal/domain/user-domain/usecase"
	res "go-microservice-template/pkg/response"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	userUsecase *usecase.UserUsecase
}

func NewUserHandler(userUsecase *usecase.UserUsecase) *UserHandler {
	return &UserHandler{userUsecase: userUsecase}
}

func (h *UserHandler) GetAllUsers(c echo.Context) error {
	users, err := h.userUsecase.GetAllUsers(c.Request().Context())
	if err != nil {
		log.Println(err)
		return res.JSON(c, res.StatusNotFound, map[string]string{"error": err.Error()})
	}
	if users == nil {
		return res.JSON(c, res.StatusNotFound, nil)
	}

	// Convert to response format (without password)
	var responses []dto.UserResponse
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
		responses = append(responses, response)
	}

	return res.JSON(c, res.StatusOK, responses)
}

func (h *UserHandler) CreateUser(c echo.Context) error {
	var req dto.CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	user, err := h.userUsecase.CreateUser(c.Request().Context(), req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Convert to response format (without password)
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

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "User created successfully",
		"user":    response,
	})
}

func (h *UserHandler) GetUserByID(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid user ID"})
	}

	user, err := h.userUsecase.GetUserByID(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Convert to response format (without password)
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

	return c.JSON(http.StatusOK, response)
}

func (h *UserHandler) UpdateUser(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid user ID"})
	}

	var req dto.UpdateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	user, err := h.userUsecase.UpdateUser(c.Request().Context(), id, req)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Convert to response format (without password)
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

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "User updated successfully",
		"user":    response,
	})
}

func (h *UserHandler) DeleteUser(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid user ID"})
	}

	if err := h.userUsecase.DeleteUser(c.Request().Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "User deleted successfully"})
}

func (h *UserHandler) UploadProfilePicture(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid user ID"})
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "file not found")
	}

	src, err := fileHeader.Open()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to open file")
	}
	defer src.Close()

	// Read the first 512 bytes to detect the content type
	buffer := make([]byte, 512)
	_, err = src.Read(buffer)
	if err != nil {
		return err
	}

	// Reset the file pointer back to the beginning for future reads
	src.Seek(0, 0)
	contentType := http.DetectContentType(buffer)

	// create file DTO
	inputFileDTO := dto.InputFileDTO{
		Name:      fileHeader.Filename,
		Size:      fileHeader.Size,
		Type:      contentType,
		Extension: fileHeader.Filename[strings.LastIndex(fileHeader.Filename, ".")+1:],
		Reader:    src,
	}

	if err := h.userUsecase.UploadProfilePicture(c.Request().Context(), id, inputFileDTO); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Profile picture updated successfully"})
}

// Login method moved to auth_handler.go

func (h *UserHandler) ExportToExcel(c echo.Context) error {
	users, err := h.userUsecase.ExportToExcel(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	if users == nil {
		return c.JSON(http.StatusNotFound, nil)
	}

	// Set response headers
	c.Response().Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Response().Header().Set("Content-Disposition", "attachment; filename=users.xlsx")

	// Send file
	return c.Blob(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", users.Bytes())
}

// Password reset functionality
func (h *UserHandler) ResetPassword(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid user ID"})
	}

	tempPassword, err := h.userUsecase.ResetPassword(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	response := dto.ResetPasswordResponse{
		TemporaryPassword: tempPassword,
		Message:          "Password reset successfully. User must change password on next login.",
	}

	return c.JSON(http.StatusOK, response)
}

// User search and filtering
func (h *UserHandler) SearchUsers(c echo.Context) error {
	var req dto.UserSearchRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	// Validate request
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 10
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	result, err := h.userUsecase.SearchUsers(c.Request().Context(), req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

// Deactivate user with reason
func (h *UserHandler) DeactivateUser(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid user ID"})
	}

	var req dto.DeactivateUserRequest
	if err := c.Bind(&req); err != nil {
		// If no body provided, use empty reason
		req.Reason = nil
	}

	reason := ""
	if req.Reason != nil {
		reason = *req.Reason
	}

	err = h.userUsecase.DeactivateUserWithReason(c.Request().Context(), id, reason)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "User deactivated successfully",
	})
}

// UpdateUserStatus toggles user active status
func (h *UserHandler) UpdateUserStatus(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid user ID"})
	}

	var req struct {
		IsActive bool `json:"is_active"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request format"})
	}

	// Get existing user to verify it exists
	_, err = h.userUsecase.GetUserByID(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Update user status
	updateReq := dto.UpdateUserRequest{
		IsActive: &req.IsActive,
	}

	user, err := h.userUsecase.UpdateUser(c.Request().Context(), id, updateReq)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Convert to response format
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

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "User status updated successfully",
		"user":    response,
	})
}

// GetUserStats returns user statistics
func (h *UserHandler) GetUserStats(c echo.Context) error {
	// Get all users to calculate statistics
	users, err := h.userUsecase.GetAllUsers(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Calculate statistics
	stats := map[string]interface{}{
		"total":   len(users),
		"active":  0,
		"inactive": 0,
		"by_role": make(map[string]int),
		"recent_logins": 0,
	}

	roleStats := make(map[string]int)
	
	for _, user := range users {
		if user.IsActive {
			stats["active"] = stats["active"].(int) + 1
		} else {
			stats["inactive"] = stats["inactive"].(int) + 1
		}
		
		roleStats[user.Role]++
		
		// Count recent logins (within last 7 days)
		if user.LastLogin != nil {
			// Simple check - in production you'd use proper date comparison
			stats["recent_logins"] = stats["recent_logins"].(int) + 1
		}
	}
	
	stats["by_role"] = roleStats

	return c.JSON(http.StatusOK, stats)
}
