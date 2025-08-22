package middleware

import (
	"fmt"
	"log"
	"runtime"
	"time"

	"github.com/labstack/echo/v4"
)

// DebugConfig holds debug middleware configuration
type DebugConfig struct {
	Enabled bool
}

// DebugMiddleware returns a middleware that logs detailed request/response information when debug mode is enabled
func DebugMiddleware(config DebugConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if !config.Enabled {
				return next(c)
			}

			// Start timing
			start := time.Now()
			
			// Log request details
			req := c.Request()
			log.Printf("🔍 [DEBUG] ==================== REQUEST START ====================")
			log.Printf("🔍 [DEBUG] Request: %s %s", req.Method, req.URL.Path)
			log.Printf("🔍 [DEBUG] Headers: %v", req.Header)
			log.Printf("🔍 [DEBUG] Remote Address: %s", req.RemoteAddr)
			log.Printf("🔍 [DEBUG] User Agent: %s", req.UserAgent())

			// Execute the handler
			err := next(c)

			// Calculate response time
			duration := time.Since(start)
			
			// Log response details
			res := c.Response()
			
			// Log error details if there's an error
			if err != nil {
				log.Printf("🚨🚨🚨 [DEBUG] ==================== ERROR OCCURRED ====================")
				log.Printf("🚨 [DEBUG] ERROR: %v", err)
				log.Printf("🚨 [DEBUG] ERROR TYPE: %T", err)
				log.Printf("🚨 [DEBUG] REQUEST: %s %s", req.Method, req.URL.Path)
				
				// Log stack trace for debugging
				buf := make([]byte, 2048)
				n := runtime.Stack(buf, false)
				log.Printf("🚨 [DEBUG] STACK TRACE:\n%s", buf[:n])
				log.Printf("🚨🚨🚨 [DEBUG] ==================== ERROR END ====================")
			}
			
			log.Printf("🔍 [DEBUG] Response: %d %s (%v)", res.Status, req.URL.Path, duration)
			log.Printf("🔍 [DEBUG] ==================== REQUEST END ====================")

			return err
		}
	}
}

// ErrorHandler returns a custom error handler that logs detailed error information when debug mode is enabled
func DebugErrorHandler(config DebugConfig) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if config.Enabled {
			log.Printf("🚨🚨🚨 [DEBUG] ==================== HTTP ERROR HANDLER ====================")
			log.Printf("🚨 [DEBUG] HTTP ERROR: %v", err)
			log.Printf("🚨 [DEBUG] ERROR TYPE: %T", err)
			log.Printf("🚨 [DEBUG] REQUEST: %s %s", c.Request().Method, c.Request().URL.Path)
			log.Printf("🚨 [DEBUG] REMOTE IP: %s", c.RealIP())
			
			// Log stack trace
			buf := make([]byte, 4096)
			n := runtime.Stack(buf, false)
			log.Printf("🚨 [DEBUG] FULL STACK TRACE:\n%s", buf[:n])
			log.Printf("🚨🚨🚨 [DEBUG] ==================== HTTP ERROR END ====================")
		}

		// Use Echo's default error handler
		c.Echo().DefaultHTTPErrorHandler(err, c)
	}
}

// PanicRecoveryMiddleware returns a middleware that recovers from panics and logs them when debug mode is enabled
func PanicRecoveryMiddleware(config DebugConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) (err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("panic recovered: %v", r)
					
					if config.Enabled {
						log.Printf("🚨 [DEBUG] PANIC: %v", r)
						log.Printf("🚨 [DEBUG] Request: %s %s", c.Request().Method, c.Request().URL.Path)
						
						// Log full stack trace
						buf := make([]byte, 4096)
						n := runtime.Stack(buf, true)
						log.Printf("🚨 [DEBUG] Full stack trace:\n%s", buf[:n])
					}
				}
			}()
			
			return next(c)
		}
	}
}

// DatabaseDebugLogger logs database operations when debug mode is enabled
func DatabaseDebugLog(config DebugConfig, operation string, query string, args ...interface{}) {
	if config.Enabled {
		log.Printf("🗄️  [DEBUG] DB Operation: %s", operation)
		log.Printf("🗄️  [DEBUG] Query: %s", query)
		if len(args) > 0 {
			log.Printf("🗄️  [DEBUG] Args: %v", args)
		}
	}
}

// APIDebugLog logs API-specific information when debug mode is enabled
func APIDebugLog(config DebugConfig, message string, data ...interface{}) {
	if config.Enabled {
		if len(data) > 0 {
			log.Printf("🔧 [DEBUG] API: %s - Data: %v", message, data)
		} else {
			log.Printf("🔧 [DEBUG] API: %s", message)
		}
	}
}

// APIErrorLog logs API errors with enhanced visibility
func APIErrorLog(config DebugConfig, message string, err error, data ...interface{}) {
	if config.Enabled {
		log.Printf("🚨🚨🚨 [DEBUG] ==================== API ERROR ====================")
		log.Printf("🚨 [DEBUG] API ERROR: %s", message)
		log.Printf("🚨 [DEBUG] ERROR: %v", err)
		log.Printf("🚨 [DEBUG] ERROR TYPE: %T", err)
		if len(data) > 0 {
			log.Printf("🚨 [DEBUG] CONTEXT DATA: %v", data)
		}
		
		// Log stack trace for API errors
		buf := make([]byte, 2048)
		n := runtime.Stack(buf, false)
		log.Printf("🚨 [DEBUG] API ERROR STACK TRACE:\n%s", buf[:n])
		log.Printf("🚨🚨🚨 [DEBUG] ==================== API ERROR END ====================")
	}
}