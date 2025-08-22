package app

import (
	"database/sql"
	changeRequestHandler "go-microservice-template/internal/domain/change-domain/handler"
	changeRequestPostgres "go-microservice-template/internal/domain/change-domain/repository/postgres"
	changeRequestUsecase "go-microservice-template/internal/domain/change-domain/usecase"
	notificationHandler "go-microservice-template/internal/domain/notification-domain/handler"
	notificationPostgres "go-microservice-template/internal/domain/notification-domain/repository/postgres"
	notificationUsecase "go-microservice-template/internal/domain/notification-domain/usecase"
	serviceHandler "go-microservice-template/internal/domain/service-domain/handler"
	servicePostgres "go-microservice-template/internal/domain/service-domain/repository/postgres"
	serviceUsecase "go-microservice-template/internal/domain/service-domain/usecase"
	userHandler "go-microservice-template/internal/domain/user-domain/handler"
	userPostgres "go-microservice-template/internal/domain/user-domain/repository/postgres"
	userUsecase "go-microservice-template/internal/domain/user-domain/usecase"
	"go-microservice-template/pkg/config"

	"github.com/minio/minio-go/v7"
)

// TEST COMMIT
// Initialize repositories, usecases and handlers for reuse
func InitUserDomainHandler(db *sql.DB, mc *minio.Client, jwtConfig *config.JWTConfig) *userHandler.UserDomainHandlers {
	// Initialize repositories
	userRepo := userPostgres.NewUserRepository(db)
	
	// Initialize usecases
	userUsecaseInstance := userUsecase.NewUserUsecase(userRepo, mc)
	authUsecaseInstance := userUsecase.NewAuthUsecase(userRepo, jwtConfig)
	
	// Initialize handlers
	userHandlerInstance := userHandler.NewUserHandler(userUsecaseInstance)
	authHandlerInstance := userHandler.NewAuthHandler(authUsecaseInstance)

	return &userHandler.UserDomainHandlers{
		UserHandler: userHandlerInstance,
		AuthHandler: authHandlerInstance,
	}
}

// Initialize notification domain handlers
func InitNotificationDomainHandler(db *sql.DB) *notificationHandler.NotificationDomainHandlers {
	// Initialize repositories
	notificationRepo := notificationPostgres.NewNotificationRepository(db)
	// Initialize usecases
	notificationUsecaseInstance := notificationUsecase.NewNotificationUsecase(notificationRepo)
	// Initialize handlers
	notificationHandlerInstance := notificationHandler.NewNotificationHandler(notificationUsecaseInstance)

	return &notificationHandler.NotificationDomainHandlers{
		NotificationHandler: notificationHandlerInstance,
	}
}

// Initialize service domain handlers
func InitServiceDomainHandler(db *sql.DB) *serviceHandler.ServiceDomainHandlers {
	// Initialize repositories
	serviceRepo := servicePostgres.NewServiceRepository(db)
	// Initialize usecases
	serviceUsecaseInstance := serviceUsecase.NewServiceUsecase(serviceRepo)
	// Initialize handlers
	serviceHandlerInstance := serviceHandler.NewServiceHandler(serviceUsecaseInstance)

	return &serviceHandler.ServiceDomainHandlers{
		ServiceHandler: serviceHandlerInstance,
	}
}

// Initialize change request domain handlers
func InitChangeRequestDomainHandler(db *sql.DB) *changeRequestHandler.ChangeRequestDomainHandlers {
	// Initialize repositories
	changeRequestRepo := changeRequestPostgres.NewChangeRequestRepository(db)
	changeRequestCommentRepo := changeRequestPostgres.NewChangeRequestCommentRepository(db)

	// Initialize usecases
	changeRequestUsecaseInstance := changeRequestUsecase.NewChangeRequestUsecase(changeRequestRepo)
	changeRequestCommentUsecaseInstance := changeRequestUsecase.NewChangeRequestCommentUsecase(changeRequestCommentRepo)

	// Initialize handlers
	changeRequestHandlerInstance := changeRequestHandler.NewChangeRequestHandler(changeRequestUsecaseInstance)
	changeRequestCommentHandlerInstance := changeRequestHandler.NewChangeRequestCommentHandler(changeRequestCommentUsecaseInstance)

	return &changeRequestHandler.ChangeRequestDomainHandlers{
		ChangeRequestHandler:        changeRequestHandlerInstance,
		ChangeRequestCommentHandler: changeRequestCommentHandlerInstance,
	}
}
