package usecase

import (
	"bytes"
	"context"
	"fmt"
	"go-microservice-template/internal/domain/notification-domain/dto"
	"go-microservice-template/internal/domain/notification-domain/entity"
	"go-microservice-template/internal/domain/notification-domain/repository"

	"github.com/xuri/excelize/v2"
)

type NotificationUsecase struct {
	notificationRepo repository.NotificationRepo
}

func NewNotificationUsecase(
	notificationRepo repository.NotificationRepo,
) *NotificationUsecase {
	return &NotificationUsecase{
		notificationRepo: notificationRepo,
	}
}

func (u *NotificationUsecase) GetAllNotifications(ctx context.Context) ([]entity.Notification, error) {
	return u.notificationRepo.GetAllNotifications()
}

func (u *NotificationUsecase) GetNotificationByID(ctx context.Context, id int) (*entity.Notification, error) {
	return u.notificationRepo.GetNotificationByID(id)
}

func (u *NotificationUsecase) GetNotificationsByUserID(ctx context.Context, userID int) ([]entity.Notification, error) {
	return u.notificationRepo.GetNotificationsByUserID(userID)
}

func (u *NotificationUsecase) CreateNotification(ctx context.Context, req dto.CreateNotificationRequest) (*entity.Notification, error) {
	// Set default type if not provided
	notificationType := req.Type
	if notificationType == "" {
		notificationType = "info"
	}

	notification := entity.Notification{
		Message: req.Message,
		Type:    notificationType,
		UserID:  req.UserID,
	}

	return u.notificationRepo.CreateNotification(notification)
}

func (u *NotificationUsecase) UpdateNotification(ctx context.Context, id int, req dto.UpdateNotificationRequest) (*entity.Notification, error) {
	// Get existing notification
	existingNotification, err := u.notificationRepo.GetNotificationByID(id)
	if err != nil {
		return nil, fmt.Errorf("notification not found: %v", err)
	}

	// Update fields if provided
	if req.Message != nil {
		existingNotification.Message = *req.Message
	}
	if req.Type != nil {
		existingNotification.Type = *req.Type
	}
	if req.UserID != nil {
		existingNotification.UserID = *req.UserID
	}

	return u.notificationRepo.UpdateNotification(id, *existingNotification)
}

func (u *NotificationUsecase) DeleteNotification(ctx context.Context, id int) error {
	return u.notificationRepo.DeleteNotification(id)
}

func (u *NotificationUsecase) MarkAsRead(ctx context.Context, id int) error {
	return u.notificationRepo.MarkAsRead(id)
}

func (u *NotificationUsecase) ExportToExcel(ctx context.Context) (*bytes.Buffer, error) {
	// Get all notifications
	notifications, err := u.notificationRepo.GetAllNotifications()
	if err != nil {
		return nil, fmt.Errorf("failed to get notifications: %v", err)
	}
	if len(notifications) == 0 {
		return nil, fmt.Errorf("no notifications found")
	}

	// Create a new Excel file
	f := excelize.NewFile()

	// Create a new sheet
	sheetName := "Notifications"
	f.SetSheetName("Sheet1", sheetName)

	// Set the headers
	headers := []string{"ID", "Message", "Type", "User ID", "Created At"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, header)
	}

	// Set the data
	for i, notification := range notifications {
		cellID, _ := excelize.CoordinatesToCellName(1, i+2)
		cellMessage, _ := excelize.CoordinatesToCellName(2, i+2)
		cellType, _ := excelize.CoordinatesToCellName(3, i+2)
		cellUserID, _ := excelize.CoordinatesToCellName(4, i+2)
		cellCreatedAt, _ := excelize.CoordinatesToCellName(5, i+2)

		f.SetCellValue(sheetName, cellID, notification.ID)
		f.SetCellValue(sheetName, cellMessage, notification.Message)
		f.SetCellValue(sheetName, cellType, notification.Type)
		f.SetCellValue(sheetName, cellUserID, notification.UserID)
		f.SetCellValue(sheetName, cellCreatedAt, notification.CreatedAt.Format("2006-01-02 15:04:05"))
	}

	// Save to buffer
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, fmt.Errorf("failed to write excel file: %v", err)
	}

	return &buf, nil
}
