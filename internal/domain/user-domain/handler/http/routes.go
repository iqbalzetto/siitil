package http

import (
	"go-microservice-template/internal/domain/user-domain/handler"
	"go-microservice-template/pkg/config"

	"github.com/labstack/echo/v4"
)

func InitRoutes(e *echo.Echo, userDomainHandlers *handler.UserDomainHandlers, jwtConfig *config.JWTConfig) {
	// Setup authentication routes
	if userDomainHandlers.AuthHandler != nil {
		SetupAuthRoutes(e, userDomainHandlers.AuthHandler, jwtConfig)
	}

	// Setup user management routes with proper authorization
	SetupUserManagementRoutes(e, userDomainHandlers.UserHandler, jwtConfig)
}


