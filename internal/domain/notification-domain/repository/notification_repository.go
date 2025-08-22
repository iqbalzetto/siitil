package repository

import "go-microservice-template/internal/domain/notification-domain/entity"

type NotificationRepo interface {
	GetAllNotifications() ([]entity.Notification, error)
	GetNotificationByID(id int) (*entity.Notification, error)
	GetNotificationsByUserID(userID int) ([]entity.Notification, error)
	CreateNotification(notification entity.Notification) (*entity.Notification, error)
	UpdateNotification(id int, notification entity.Notification) (*entity.Notification, error)
	DeleteNotification(id int) error
	MarkAsRead(id int) error
}
