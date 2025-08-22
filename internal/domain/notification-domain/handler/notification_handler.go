package handler

import (
	"database/sql"
	"errors"
	"go-microservice-template/internal/domain/notification-domain/dto"
	"go-microservice-template/internal/domain/notification-domain/usecase"
	res "go-microservice-template/pkg/response"
	"log"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type NotificationHandler struct {
	notificationUsecase *usecase.NotificationUsecase
}

func NewNotificationHandler(notificationUsecase *usecase.NotificationUsecase) *NotificationHandler {
	return &NotificationHandler{notificationUsecase: notificationUsecase}
}

func (h *NotificationHandler) GetAllNotifications(c echo.Context) error {
	notifications, err := h.notificationUsecase.GetAllNotifications(c.Request().Context())
	if err != nil {
		log.Println(err)
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	if notifications == nil {
		return res.JSON(c, res.StatusNotFound, nil)
	}

	// Convert to response format
	var responses []dto.NotificationResponse
	for _, notification := range notifications {
		response := dto.NotificationResponse{
			ID:        notification.ID,
			Message:   notification.Message,
			Type:      notification.Type,
			CreatedAt: notification.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UserID:    notification.UserID,
		}
		responses = append(responses, response)
	}

	return res.JSON(c, res.StatusOK, responses)
}

func (h *NotificationHandler) GetNotificationByID(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid notification ID"})
	}

	notification, err := h.notificationUsecase.GetNotificationByID(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Notification not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Convert to response format
	response := dto.NotificationResponse{
		ID:        notification.ID,
		Message:   notification.Message,
		Type:      notification.Type,
		CreatedAt: notification.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UserID:    notification.UserID,
	}

	return c.JSON(http.StatusOK, response)
}

func (h *NotificationHandler) GetNotificationsByUserID(c echo.Context) error {
	userIDStr := c.Param("userId")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid user ID"})
	}

	notifications, err := h.notificationUsecase.GetNotificationsByUserID(c.Request().Context(), userID)
	if err != nil {
		log.Println(err)
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Convert to response format
	var responses []dto.NotificationResponse
	for _, notification := range notifications {
		response := dto.NotificationResponse{
			ID:        notification.ID,
			Message:   notification.Message,
			Type:      notification.Type,
			CreatedAt: notification.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UserID:    notification.UserID,
		}
		responses = append(responses, response)
	}

	return res.JSON(c, res.StatusOK, responses)
}

func (h *NotificationHandler) CreateNotification(c echo.Context) error {
	var req dto.CreateNotificationRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	notification, err := h.notificationUsecase.CreateNotification(c.Request().Context(), req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Convert to response format
	response := dto.NotificationResponse{
		ID:        notification.ID,
		Message:   notification.Message,
		Type:      notification.Type,
		CreatedAt: notification.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UserID:    notification.UserID,
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message":      "Notification created successfully",
		"notification": response,
	})
}

func (h *NotificationHandler) UpdateNotification(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid notification ID"})
	}

	var req dto.UpdateNotificationRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	notification, err := h.notificationUsecase.UpdateNotification(c.Request().Context(), id, req)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Notification not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Convert to response format
	response := dto.NotificationResponse{
		ID:        notification.ID,
		Message:   notification.Message,
		Type:      notification.Type,
		CreatedAt: notification.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UserID:    notification.UserID,
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":      "Notification updated successfully",
		"notification": response,
	})
}

func (h *NotificationHandler) DeleteNotification(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid notification ID"})
	}

	if err := h.notificationUsecase.DeleteNotification(c.Request().Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Notification not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Notification deleted successfully"})
}

func (h *NotificationHandler) MarkAsRead(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid notification ID"})
	}

	if err := h.notificationUsecase.MarkAsRead(c.Request().Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Notification not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Notification marked as read"})
}

func (h *NotificationHandler) ExportToExcel(c echo.Context) error {
	notifications, err := h.notificationUsecase.ExportToExcel(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	if notifications == nil {
		return c.JSON(http.StatusNotFound, nil)
	}

	// Set response headers
	c.Response().Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Response().Header().Set("Content-Disposition", "attachment; filename=notifications.xlsx")

	// Send file
	return c.Blob(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", notifications.Bytes())
}
