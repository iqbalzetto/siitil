package postgres

import (
	"database/sql"
	"fmt"
	"go-microservice-template/internal/domain/notification-domain/entity"
)

type NotificationPostgresRepo struct {
	DB *sql.DB
}

func NewNotificationRepository(db *sql.DB) *NotificationPostgresRepo {
	return &NotificationPostgresRepo{DB: db}
}

func (r *NotificationPostgresRepo) GetAllNotifications() ([]entity.Notification, error) {
	query := `
		SELECT id, message, type, created_at, user_id 
		FROM notifications 
		ORDER BY created_at DESC`

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %v", err)
	}
	defer rows.Close()

	var notifications []entity.Notification
	for rows.Next() {
		var notification entity.Notification
		err := rows.Scan(
			&notification.ID,
			&notification.Message,
			&notification.Type,
			&notification.CreatedAt,
			&notification.UserID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}
		notifications = append(notifications, notification)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %v", err)
	}

	return notifications, nil
}

func (r *NotificationPostgresRepo) GetNotificationByID(id int) (*entity.Notification, error) {
	query := `
		SELECT id, message, type, created_at, user_id 
		FROM notifications 
		WHERE id = $1`

	var notification entity.Notification
	err := r.DB.QueryRow(query, id).Scan(
		&notification.ID,
		&notification.Message,
		&notification.Type,
		&notification.CreatedAt,
		&notification.UserID,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("notification not found")
		}
		return nil, fmt.Errorf("failed to get notification: %v", err)
	}

	return &notification, nil
}

func (r *NotificationPostgresRepo) GetNotificationsByUserID(userID int) ([]entity.Notification, error) {
	query := `
		SELECT id, message, type, created_at, user_id 
		FROM notifications 
		WHERE user_id = $1 
		ORDER BY created_at DESC`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %v", err)
	}
	defer rows.Close()

	var notifications []entity.Notification
	for rows.Next() {
		var notification entity.Notification
		err := rows.Scan(
			&notification.ID,
			&notification.Message,
			&notification.Type,
			&notification.CreatedAt,
			&notification.UserID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}
		notifications = append(notifications, notification)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %v", err)
	}

	return notifications, nil
}

func (r *NotificationPostgresRepo) CreateNotification(notification entity.Notification) (*entity.Notification, error) {
	query := `
		INSERT INTO notifications (message, type, user_id) 
		VALUES ($1, $2, $3) 
		RETURNING id, message, type, created_at, user_id`

	var createdNotification entity.Notification
	err := r.DB.QueryRow(
		query,
		notification.Message,
		notification.Type,
		notification.UserID,
	).Scan(
		&createdNotification.ID,
		&createdNotification.Message,
		&createdNotification.Type,
		&createdNotification.CreatedAt,
		&createdNotification.UserID,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create notification: %v", err)
	}

	return &createdNotification, nil
}

func (r *NotificationPostgresRepo) UpdateNotification(id int, notification entity.Notification) (*entity.Notification, error) {
	query := `
		UPDATE notifications 
		SET message = $1, type = $2, user_id = $3 
		WHERE id = $4 
		RETURNING id, message, type, created_at, user_id`

	var updatedNotification entity.Notification
	err := r.DB.QueryRow(
		query,
		notification.Message,
		notification.Type,
		notification.UserID,
		id,
	).Scan(
		&updatedNotification.ID,
		&updatedNotification.Message,
		&updatedNotification.Type,
		&updatedNotification.CreatedAt,
		&updatedNotification.UserID,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("notification not found")
		}
		return nil, fmt.Errorf("failed to update notification: %v", err)
	}

	return &updatedNotification, nil
}

func (r *NotificationPostgresRepo) DeleteNotification(id int) error {
	query := `DELETE FROM notifications WHERE id = $1`

	result, err := r.DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete notification: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("notification not found")
	}

	return nil
}

func (r *NotificationPostgresRepo) MarkAsRead(id int) error {
	// Note: This would typically update a 'is_read' column
	// Since the table doesn't have this column, this is a placeholder
	query := `SELECT id FROM notifications WHERE id = $1`

	var notificationID int
	err := r.DB.QueryRow(query, id).Scan(&notificationID)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("notification not found")
		}
		return fmt.Errorf("failed to mark notification as read: %v", err)
	}

	// In a real implementation, you would update an 'is_read' column
	// UPDATE notifications SET is_read = true WHERE id = $1

	return nil
}
