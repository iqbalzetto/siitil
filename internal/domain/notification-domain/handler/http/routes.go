package http

import (
	"go-microservice-template/internal/domain/notification-domain/handler"
	"go-microservice-template/pkg/auth"
	"go-microservice-template/pkg/config"

	"github.com/labstack/echo/v4"
)

func InitNotificationRoutes(e *echo.Echo, notificationDomainHandlers *handler.NotificationDomainHandlers, jwtConfig *config.JWTConfig) {
	// Apply authentication middleware to notification routes
	notificationGroup := e.Group("/v1/notifications")
	notificationGroup.Use(auth.AuthenticatedMiddleware(jwtConfig))
	notificationGroup.Use(auth.LoggingMiddleware())

	// Notification permissions based on role
	notificationGroup.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			method := c.Request().Method
			userRole := c.Get("user_role").(string)

			if method == "GET" {
				// All authenticated users can read notifications
				return next(c)
			}

			if method == "POST" || method == "PUT" || method == "PATCH" {
				// Product Managers, Management, and Administrators can create/update notifications
				if userRole == "Product Manager" || userRole == "Management" || userRole == "Administrator" {
					return next(c)
				}
			}

			if method == "DELETE" {
				// Only Management and Administrators can delete notifications
				if userRole == "Management" || userRole == "Administrator" {
					return next(c)
				}
			}

			return echo.NewHTTPError(403, "Insufficient permissions")
		}
	})

	notificationGroup.GET("", notificationDomainHandlers.NotificationHandler.GetAllNotifications)
	notificationGroup.POST("", notificationDomainHandlers.NotificationHandler.CreateNotification)
	notificationGroup.GET("/export-to-excel", notificationDomainHandlers.NotificationHandler.ExportToExcel)
	notificationGroup.GET("/user/:userId", notificationDomainHandlers.NotificationHandler.GetNotificationsByUserID)
	notificationGroup.GET("/:id", notificationDomainHandlers.NotificationHandler.GetNotificationByID)
	notificationGroup.PUT("/:id", notificationDomainHandlers.NotificationHandler.UpdateNotification)
	notificationGroup.DELETE("/:id", notificationDomainHandlers.NotificationHandler.DeleteNotification)
	notificationGroup.PATCH("/:id/read", notificationDomainHandlers.NotificationHandler.MarkAsRead)
}
