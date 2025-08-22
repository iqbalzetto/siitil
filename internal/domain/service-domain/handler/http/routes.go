package http

import (
	"go-microservice-template/internal/domain/service-domain/handler"
	"go-microservice-template/pkg/auth"
	"go-microservice-template/pkg/config"

	"github.com/labstack/echo/v4"
)

func InitServiceRoutes(e *echo.Echo, serviceDomainHandlers *handler.ServiceDomainHandlers, jwtConfig *config.JWTConfig) {
	// Apply authentication middleware to service routes
	serviceGroup := e.Group("/v1/services")
	serviceGroup.Use(auth.AuthenticatedMiddleware(jwtConfig))
	serviceGroup.Use(auth.LoggingMiddleware())

	// Service permissions: Requestors read-only, others full access
	serviceGroup.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			method := c.Request().Method
			userRole := c.Get("user_role").(string)

			if method == "GET" {
				// All authenticated users can read services
				return next(c)
			}

			// Only Product Managers, Management, and Administrators can modify services
			if userRole == "Product Manager" || userRole == "Management" || userRole == "Administrator" {
				return next(c)
			}

			return echo.NewHTTPError(403, "Insufficient permissions")
		}
	})

	serviceGroup.GET("", serviceDomainHandlers.ServiceHandler.GetAllServices)
	serviceGroup.POST("", serviceDomainHandlers.ServiceHandler.CreateService)
	serviceGroup.GET("/export-to-excel", serviceDomainHandlers.ServiceHandler.ExportToExcel)
	serviceGroup.POST("/search", serviceDomainHandlers.ServiceHandler.SearchServices)
	serviceGroup.GET("/code/:code", serviceDomainHandlers.ServiceHandler.GetServiceByCode)
	serviceGroup.GET("/category/:category", serviceDomainHandlers.ServiceHandler.GetServicesByCategory)
	serviceGroup.GET("/:id", serviceDomainHandlers.ServiceHandler.GetServiceByID)
	serviceGroup.PUT("/:id", serviceDomainHandlers.ServiceHandler.UpdateService)
	serviceGroup.DELETE("/:id", serviceDomainHandlers.ServiceHandler.DeleteService)
}
