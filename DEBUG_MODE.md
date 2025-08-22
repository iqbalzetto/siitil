# Debug Mode Documentation

## Overview

The SIITIL backend includes a comprehensive debug mode that provides detailed logging and error information to help with development and troubleshooting.

## Configuration

Debug mode is controlled by the `DEBUG_MODE` environment variable in the `.env` file:

```env
DEBUG_MODE=true  # Enable debug mode
DEBUG_MODE=false # Disable debug mode (default)
```

## Features

### 1. Request/Response Logging
When debug mode is enabled, the system logs:
- HTTP method and path for each request
- Request headers and remote address
- Response status codes and timing
- User agent information

### 2. Error Logging with Stack Traces
- Detailed error messages with full context
- Stack traces for debugging
- Panic recovery with detailed logging
- HTTP error handler with enhanced logging

### 3. API Operation Logging
- Authentication attempts and results
- Database operations (when implemented)
- Business logic operations
- Token refresh operations

### 4. Database Debug Logging
The system includes utilities for logging database operations:
```go
debugMiddleware.DatabaseDebugLog(debugConfig, "SELECT", "SELECT * FROM users WHERE id = ?", userID)
```

### 5. Custom API Debug Logging
Handlers can use the debug logging utilities:
```go
debugMiddleware.APIDebugLog(debugConfig, "Operation started", "param1", value1, "param2", value2)
```

## Log Format

Debug logs use specific prefixes for easy identification:
- `🔍 [DEBUG]` - General debug information
- `🚨 [DEBUG]` - Error information with stack traces
- `🗄️ [DEBUG]` - Database operations
- `🔧 [DEBUG]` - API-specific operations

## Example Output

When debug mode is enabled, you'll see logs like:

```
🔍 [DEBUG] Debug mode is ENABLED
🔍 [DEBUG] Environment: localhost
🔍 [DEBUG] Port: 4001
🚀 [DEBUG] Starting server on :4001
🔍 [DEBUG] Request: POST /v1/auth/login
🔍 [DEBUG] Headers: map[Content-Type:[application/json] ...]
🔧 [DEBUG] API: Login attempt started - Data: [IP: 127.0.0.1]
🔧 [DEBUG] API: Attempting authentication - Data: [username: testuser]
🔧 [DEBUG] API: Login successful - Data: [username: testuser]
🔍 [DEBUG] Response: 200 /v1/auth/login (45.2ms)
```

## Security Considerations

⚠️ **Important**: Debug mode should **NEVER** be enabled in production environments as it:
- Logs sensitive information
- Exposes internal system details
- May impact performance
- Could expose security vulnerabilities

## Usage in Development

1. Set `DEBUG_MODE=true` in your `.env` file
2. Restart the application
3. Monitor the console output for detailed logs
4. Use the logs to troubleshoot issues and understand application flow

## Adding Debug Logging to New Handlers

To add debug logging to new handlers:

1. Import the debug middleware:
```go
import debugMiddleware "go-microservice-template/pkg/middleware"
```

2. Initialize debug config in your handler:
```go
type MyHandler struct {
    debugConfig debugMiddleware.DebugConfig
}

func NewMyHandler() *MyHandler {
    debugMode := os.Getenv("DEBUG_MODE") == "true"
    return &MyHandler{
        debugConfig: debugMiddleware.DebugConfig{Enabled: debugMode},
    }
}
```

3. Add debug logs in your methods:
```go
func (h *MyHandler) MyMethod(c echo.Context) error {
    debugMiddleware.APIDebugLog(h.debugConfig, "Operation started", "param", value)
    
    // Your logic here
    
    if err != nil {
        debugMiddleware.APIDebugLog(h.debugConfig, "Operation failed", "error", err.Error())
        return err
    }
    
    debugMiddleware.APIDebugLog(h.debugConfig, "Operation completed successfully")
    return nil
}
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `DEBUG_MODE` | `false` | Enable/disable debug mode |
| `APP_ENV` | `development` | Application environment |
| `APP_PORT` | `4001` | Server port |

## Performance Impact

Debug mode has minimal performance impact in development but should be disabled in production:
- Additional logging I/O operations
- Stack trace generation
- Extra string formatting
- Memory usage for log buffers