package auth

import (
	"net/http"
	"time"

	"go-microservice-template/pkg/config"

	"github.com/labstack/echo/v4"
	"golang.org/x/time/rate"
)

// AuthMiddleware validates JWT tokens and sets user context
func AuthMiddleware(jwtConfig *config.JWTConfig) echo.MiddlewareFunc {
	jwtService := NewJWTService(jwtConfig)
	
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Extract token from Authorization header
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, map[string]interface{}{
					"error": "Missing authorization header",
					"code":  "MISSING_AUTH_HEADER",
				})
			}

			// Check Bearer token format
			token := ExtractTokenFromHeader(authHeader)
			if token == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, map[string]interface{}{
					"error": "Invalid authorization header format",
					"code":  "INVALID_AUTH_FORMAT",
				})
			}

			// Validate token
			claims, err := jwtService.ValidateToken(token)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, map[string]interface{}{
					"error": "Invalid or expired token",
					"code":  "INVALID_TOKEN",
				})
			}

			// Set user information in context
			c.Set("user_id", claims.UserID)
			c.Set("username", claims.Username)
			c.Set("user_email", claims.Email)
			c.Set("user_role", claims.Role)

			return next(c)
		}
	}
}

// OptionalAuthMiddleware validates JWT tokens if present but doesn't require them
func OptionalAuthMiddleware(jwtConfig *config.JWTConfig) echo.MiddlewareFunc {
	jwtService := NewJWTService(jwtConfig)
	
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Extract token from Authorization header
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader != "" {
				token := ExtractTokenFromHeader(authHeader)
				if token != "" {
					// Validate token if present
					claims, err := jwtService.ValidateToken(token)
					if err == nil {
						// Set user information in context if token is valid
						c.Set("user_id", claims.UserID)
						c.Set("username", claims.Username)
						c.Set("user_email", claims.Email)
						c.Set("user_role", claims.Role)
					}
				}
			}

			return next(c)
		}
	}
}

// RequireRole middleware ensures the user has one of the specified roles
func RequireRole(roles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userRole, ok := c.Get("user_role").(string)
			if !ok {
				return echo.NewHTTPError(http.StatusUnauthorized, map[string]interface{}{
					"error": "Authentication required",
					"code":  "AUTHENTICATION_REQUIRED",
				})
			}

			// Check if user has any of the required roles
			for _, role := range roles {
				if userRole == role {
					return next(c)
				}
			}

			return echo.NewHTTPError(http.StatusForbidden, map[string]interface{}{
				"error": "Insufficient permissions",
				"code":  "INSUFFICIENT_PERMISSIONS",
				"required_roles": roles,
				"user_role": userRole,
			})
		}
	}
}

// RequirePermission middleware checks if user has specific permissions based on role
func RequirePermission(resource, action string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userRole, ok := c.Get("user_role").(string)
			if !ok {
				return echo.NewHTTPError(http.StatusUnauthorized, map[string]interface{}{
					"error": "Authentication required",
					"code":  "AUTHENTICATION_REQUIRED",
				})
			}

			// Check permissions based on role and resource
			if !hasPermission(userRole, resource, action) {
				return echo.NewHTTPError(http.StatusForbidden, map[string]interface{}{
					"error": "Insufficient permissions for this action",
					"code":  "INSUFFICIENT_PERMISSIONS",
					"resource": resource,
					"action": action,
					"user_role": userRole,
				})
			}

			return next(c)
		}
	}
}

// hasPermission checks if a role has permission for a specific resource and action
func hasPermission(role, resource, action string) bool {
	permissions := map[string]map[string][]string{
		"Administrator": {
			"users":          {"create", "read", "update", "delete", "reset_password", "change_role"},
			"change_requests": {"create", "read", "update", "delete", "approve", "assess"},
			"services":       {"create", "read", "update", "delete"},
			"notifications":  {"create", "read", "update", "delete"},
		},
		"Management": {
			"change_requests": {"create", "read", "update", "approve", "assess"},
			"services":       {"create", "read", "update", "delete"},
			"notifications":  {"create", "read", "update", "delete"},
		},
		"Product Manager": {
			"change_requests": {"create", "read", "update", "assess"},
			"services":       {"create", "read", "update", "delete"},
			"notifications":  {"create", "read", "update"},
		},
		"Requestor": {
			"change_requests": {"create", "read", "update_own"},
			"services":       {"read"},
			"notifications":  {"read"},
		},
	}

	rolePermissions, exists := permissions[role]
	if !exists {
		return false
	}

	resourceActions, exists := rolePermissions[resource]
	if !exists {
		return false
	}

	for _, allowedAction := range resourceActions {
		if allowedAction == action {
			return true
		}
	}

	return false
}

// RateLimitMiddleware implements rate limiting for authentication endpoints
func RateLimitMiddleware(requestsPerSecond int, burst int) echo.MiddlewareFunc {
	// Create a rate limiter for each IP address
	limiters := make(map[string]*rate.Limiter)
	
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Get client IP
			clientIP := c.RealIP()
			
			// Get or create limiter for this IP
			limiter, exists := limiters[clientIP]
			if !exists {
				limiter = rate.NewLimiter(rate.Limit(requestsPerSecond), burst)
				limiters[clientIP] = limiter
			}

			// Check if request is allowed
			if !limiter.Allow() {
				return echo.NewHTTPError(http.StatusTooManyRequests, map[string]interface{}{
					"error": "Too many requests",
					"code":  "RATE_LIMIT_EXCEEDED",
					"retry_after": "60s",
				})
			}

			return next(c)
		}
	}
}

// LoginRateLimitMiddleware implements specific rate limiting for login attempts
func LoginRateLimitMiddleware() echo.MiddlewareFunc {
	// More restrictive rate limiting for login attempts
	// 5 attempts per minute per IP
	return RateLimitMiddleware(5, 5)
}

// AdminOnlyMiddleware ensures only administrators can access the endpoint
func AdminOnlyMiddleware() echo.MiddlewareFunc {
	return RequireRole("Administrator")
}

// ManagementOrAdminMiddleware ensures only management or administrators can access
func ManagementOrAdminMiddleware() echo.MiddlewareFunc {
	return RequireRole("Management", "Administrator")
}

// AuthenticatedMiddleware is an alias for AuthMiddleware for clarity
func AuthenticatedMiddleware(jwtConfig *config.JWTConfig) echo.MiddlewareFunc {
	return AuthMiddleware(jwtConfig)
}

// CORSMiddleware handles CORS for authentication endpoints
func CORSMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			origin := c.Request().Header.Get("Origin")
			
			// Set CORS headers
			c.Response().Header().Set("Access-Control-Allow-Origin", origin)
			c.Response().Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Response().Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Response().Header().Set("Access-Control-Allow-Credentials", "true")
			c.Response().Header().Set("Access-Control-Max-Age", "86400")

			// Handle preflight requests
			if c.Request().Method == "OPTIONS" {
				return c.NoContent(http.StatusNoContent)
			}

			return next(c)
		}
	}
}

// SecurityHeadersMiddleware adds security headers to responses
func SecurityHeadersMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Add security headers
			c.Response().Header().Set("X-Content-Type-Options", "nosniff")
			c.Response().Header().Set("X-Frame-Options", "DENY")
			c.Response().Header().Set("X-XSS-Protection", "1; mode=block")
			c.Response().Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			c.Response().Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			
			return next(c)
		}
	}
}

// LoggingMiddleware logs authentication events
func LoggingMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			
			// Call next handler
			err := next(c)
			
			// Log the request
			userID := c.Get("user_id")
			userRole := c.Get("user_role")
			
			// You can implement proper logging here
			// For now, we'll just continue
			_ = start
			_ = userID
			_ = userRole
			
			return err
		}
	}
}