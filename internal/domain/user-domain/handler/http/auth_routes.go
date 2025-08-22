package http

import (
	"go-microservice-template/internal/domain/user-domain/handler"
	"go-microservice-template/pkg/auth"
	"go-microservice-template/pkg/config"

	"github.com/labstack/echo/v4"
)

// SetupAuthRoutes configures authentication routes
func SetupAuthRoutes(e *echo.Echo, authHandler *handler.AuthHandler, jwtConfig *config.JWTConfig) {
	// Authentication routes group
	authGroup := e.Group("/v1/auth")

	// Apply CORS and security headers to all auth routes
	authGroup.Use(auth.CORSMiddleware())
	authGroup.Use(auth.SecurityHeadersMiddleware())

	// Public authentication endpoints (no auth required)
	authGroup.POST("/login", authHandler.Login, auth.LoginRateLimitMiddleware())
	authGroup.POST("/refresh", authHandler.RefreshToken, auth.RateLimitMiddleware(10, 10))

	// Protected authentication endpoints (require valid JWT)
	protectedAuth := authGroup.Group("")
	protectedAuth.Use(auth.AuthenticatedMiddleware(jwtConfig))
	protectedAuth.Use(auth.LoggingMiddleware())

	protectedAuth.POST("/logout", authHandler.Logout)
	protectedAuth.GET("/me", authHandler.GetCurrentUser)
	protectedAuth.PUT("/profile", authHandler.UpdateProfile)
	protectedAuth.PUT("/password", authHandler.ChangePassword)

	// Admin-only endpoints
	adminAuth := authGroup.Group("")
	adminAuth.Use(auth.AuthenticatedMiddleware(jwtConfig))
	adminAuth.Use(auth.ManagementOrAdminMiddleware())
	adminAuth.Use(auth.LoggingMiddleware())

	adminAuth.POST("/users/:id/reset-password", authHandler.ResetPassword)
}

// SetupUserManagementRoutes configures user management routes with proper authorization
func SetupUserManagementRoutes(e *echo.Echo, userHandler *handler.UserHandler, jwtConfig *config.JWTConfig) {
	// User management routes group
	userGroup := e.Group("/v1/users")

	// Apply CORS and security headers
	userGroup.Use(auth.CORSMiddleware())
	userGroup.Use(auth.SecurityHeadersMiddleware())

	// All user management endpoints require authentication
	userGroup.Use(auth.AuthenticatedMiddleware(jwtConfig))
	userGroup.Use(auth.LoggingMiddleware())

	// Admin-only user management endpoints
	adminUsers := userGroup.Group("")
	adminUsers.Use(auth.AdminOnlyMiddleware())

	adminUsers.GET("", userHandler.GetAllUsers)
	adminUsers.POST("", userHandler.CreateUser)
	adminUsers.GET("/:id", userHandler.GetUserByID)
	adminUsers.PUT("/:id", userHandler.UpdateUser)
	adminUsers.DELETE("/:id", userHandler.DeleteUser)

	// User search and filtering (admin only)
	adminUsers.POST("/search", userHandler.SearchUsers)

	// User status management (admin only)
	adminUsers.PUT("/:id/status", userHandler.UpdateUserStatus)

	// Password reset (admin only)
	adminUsers.POST("/:id/reset-password", userHandler.ResetPassword)

	// User deactivation (admin only)
	adminUsers.POST("/:id/deactivate", userHandler.DeactivateUser)

	// User statistics (admin only)
	adminUsers.GET("/stats", userHandler.GetUserStats)

	// Profile picture upload (users can upload their own, admins can upload for anyone)
	userGroup.POST("/:id/profile-picture", userHandler.UploadProfilePicture,
		auth.RequirePermission("users", "update"))

	// Excel export (admin only)
	adminUsers.GET("/export/excel", userHandler.ExportToExcel)
}
