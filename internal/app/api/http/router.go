package http

import (
	changeRequestHandler "go-microservice-template/internal/domain/change-domain/handler"
	changeRequestRoutes "go-microservice-template/internal/domain/change-domain/handler/http"
	notificationHandler "go-microservice-template/internal/domain/notification-domain/handler"
	notificationRoutes "go-microservice-template/internal/domain/notification-domain/handler/http"
	serviceHandler "go-microservice-template/internal/domain/service-domain/handler"
	serviceRoutes "go-microservice-template/internal/domain/service-domain/handler/http"
	userHandler "go-microservice-template/internal/domain/user-domain/handler"
	userRoutes "go-microservice-template/internal/domain/user-domain/handler/http"
	"go-microservice-template/pkg/config"
	debugMiddleware "go-microservice-template/pkg/middleware"
	"net/http"
	"os"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func InitRoutes(e *echo.Echo, userDomainHandlers *userHandler.UserDomainHandlers, notificationDomainHandlers *notificationHandler.NotificationDomainHandlers, serviceDomainHandlers *serviceHandler.ServiceDomainHandlers, changeRequestDomainHandlers *changeRequestHandler.ChangeRequestDomainHandlers, jwtConfig *config.JWTConfig, debugConfig debugMiddleware.DebugConfig) {
	// Get CORS allowed origins from environment variable
	corsOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	appEnv := os.Getenv("APP_ENV")
	var allowedOrigins []string

	if corsOrigins != "" {
		allowedOrigins = strings.Split(corsOrigins, ",")
		// Trim whitespace from each origin
		for i, origin := range allowedOrigins {
			allowedOrigins[i] = strings.TrimSpace(origin)
		}
	} else if appEnv == "localhost" || appEnv == "development" {
		// In development, allow all localhost origins
		allowedOrigins = []string{"*"}
	} else {
		// Default origins for development
		allowedOrigins = []string{
			"http://localhost:5173", // Vite dev server
			"http://localhost:3000", // Alternative React dev server
			"http://127.0.0.1:5173", // Alternative localhost format
			"http://127.0.0.1:3000", // Alternative localhost format
		}
	}

	// Configure CORS middleware
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: allowedOrigins,
		AllowMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
			"X-Requested-With",
		},
		AllowCredentials: true,
	}))

	// Add panic recovery middleware
	e.Use(debugMiddleware.PanicRecoveryMiddleware(debugConfig))
	
	// Add debug middleware if enabled
	if debugConfig.Enabled {
		e.Use(debugMiddleware.DebugMiddleware(debugConfig))
	}
	
	// Add logging middleware for debugging
	e.Use(middleware.Logger())

	e.GET("/", func(c echo.Context) error {
		debugMiddleware.APIDebugLog(debugConfig, "Health check endpoint accessed")
		return c.String(http.StatusOK, "Hello, World!")
	})

	// Debug test endpoints (only available when debug mode is enabled)
	if debugConfig.Enabled {
		e.GET("/debug/error", func(c echo.Context) error {
			debugMiddleware.APIDebugLog(debugConfig, "Debug error endpoint accessed - about to cause an error")
			// This will cause a panic to test error logging
			var nilPointer *string
			_ = *nilPointer // This will panic
			return c.String(http.StatusOK, "This should not be reached")
		})

		e.GET("/debug/http-error", func(c echo.Context) error {
			debugMiddleware.APIDebugLog(debugConfig, "Debug HTTP error endpoint accessed")
			return echo.NewHTTPError(http.StatusInternalServerError, "This is a test HTTP error for debugging")
		})
	}

	// Initialize all domain routes with authentication
	userRoutes.InitRoutes(e, userDomainHandlers, jwtConfig)
	notificationRoutes.InitNotificationRoutes(e, notificationDomainHandlers, jwtConfig)
	serviceRoutes.InitServiceRoutes(e, serviceDomainHandlers, jwtConfig)
	changeRequestRoutes.SetupChangeRequestRoutes(e, changeRequestDomainHandlers, jwtConfig)
}
