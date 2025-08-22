package http

import (
	"go-microservice-template/internal/domain/change-domain/handler"
	"go-microservice-template/pkg/auth"
	"go-microservice-template/pkg/config"

	"github.com/labstack/echo/v4"
)

func SetupChangeRequestRoutes(e *echo.Echo, changeRequestDomainHandlers *handler.ChangeRequestDomainHandlers, jwtConfig *config.JWTConfig) {
	// Apply authentication middleware to change request routes
	changeGroup := e.Group("/v1/change-requests")
	changeGroup.Use(auth.AuthenticatedMiddleware(jwtConfig))
	changeGroup.Use(auth.LoggingMiddleware())

	// Apply role-based permissions for change requests
	// Requestors can create and read, Product Managers can assess, Management can approve
	changeGroup.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			method := c.Request().Method
			userRole := c.Get("user_role").(string)

			switch method {
			case "GET":
				// All authenticated users can read change requests
				return next(c)
			case "POST":
				// All authenticated users can create change requests
				return next(c)
			case "PUT", "PATCH":
				// Role-based update permissions
				if userRole == "Administrator" || userRole == "Management" {
					return next(c)
				}
				if userRole == "Product Manager" {
					// Product managers can update assessment fields
					return next(c)
				}
				if userRole == "Requestor" {
					// Requestors can only update their own requests in "Submitted" status
					// This would need additional logic to check ownership and status
					return next(c)
				}
				return echo.NewHTTPError(403, "Insufficient permissions")
			case "DELETE":
				// Only administrators can delete
				if userRole == "Administrator" {
					return next(c)
				}
				return echo.NewHTTPError(403, "Insufficient permissions")
			}

			return next(c)
		}
	})

	// Change Request routes
	changeGroup.GET("", changeRequestDomainHandlers.ChangeRequestHandler.GetAllChangeRequests)
	changeGroup.GET("/:id", changeRequestDomainHandlers.ChangeRequestHandler.GetChangeRequestByID)
	changeGroup.POST("", changeRequestDomainHandlers.ChangeRequestHandler.CreateChangeRequest)
	changeGroup.PUT("/:id", changeRequestDomainHandlers.ChangeRequestHandler.UpdateChangeRequest)
	changeGroup.DELETE("/:id", changeRequestDomainHandlers.ChangeRequestHandler.DeleteChangeRequest)

	// Search operations
	changeGroup.GET("/search", changeRequestDomainHandlers.ChangeRequestHandler.SearchChangeRequests)

	// Filter operations
	changeGroup.GET("/service/:serviceId", changeRequestDomainHandlers.ChangeRequestHandler.GetChangeRequestsByServiceID)
	changeGroup.GET("/organization/:organization", changeRequestDomainHandlers.ChangeRequestHandler.GetChangeRequestsByOrganization)
	changeGroup.GET("/risk-level/:riskLevel", changeRequestDomainHandlers.ChangeRequestHandler.GetChangeRequestsByRiskLevel)

	// Approval operations (Management only)
	approvalGroup := changeGroup.Group("")
	approvalGroup.Use(auth.ManagementOrAdminMiddleware())
	approvalGroup.PUT("/:id/approve", changeRequestDomainHandlers.ChangeRequestHandler.ApproveChangeRequest)

	// Comment routes with authentication
	commentGroup := e.Group("/v1/change-request-comments")
	commentGroup.Use(auth.AuthenticatedMiddleware(jwtConfig))
	commentGroup.Use(auth.LoggingMiddleware())

	// Comment CRUD operations
	commentGroup.GET("/change-request/:changeRequestId", changeRequestDomainHandlers.ChangeRequestCommentHandler.GetCommentsByChangeRequestID)
	commentGroup.GET("/:id", changeRequestDomainHandlers.ChangeRequestCommentHandler.GetCommentByID)
	commentGroup.POST("", changeRequestDomainHandlers.ChangeRequestCommentHandler.CreateComment)
	commentGroup.PUT("/:id", changeRequestDomainHandlers.ChangeRequestCommentHandler.UpdateComment)
	commentGroup.DELETE("/:id", changeRequestDomainHandlers.ChangeRequestCommentHandler.DeleteComment)

	// Filter operations for comments
	commentGroup.GET("/user/:userId", changeRequestDomainHandlers.ChangeRequestCommentHandler.GetCommentsByUserID)
}
