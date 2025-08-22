# User Management API Documentation

This document describes the user management endpoints implemented as part of the authentication and authorization system.

## Overview

The user management system provides comprehensive CRUD operations for managing users, including role assignment, password reset, user search and filtering, and user deactivation capabilities.

## Authentication

All user management endpoints require authentication and are restricted to administrators only, unless otherwise specified.

**Authentication Header:**
```
Authorization: Bearer <access_token>
```

## Endpoints

### 1. Get All Users

**GET** `/v1/users`

Returns a list of all users in the system.

**Response:**
```json
[
  {
    "id": 1,
    "username": "admin",
    "email": "admin@example.com",
    "full_name": "System Administrator",
    "position": "IT Manager",
    "role": "Administrator",
    "is_active": true,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z",
    "last_login": "2024-01-01T12:00:00Z"
  }
]
```

### 2. Create User

**POST** `/v1/users`

Creates a new user with role assignment.

**Request Body:**
```json
{
  "username": "newuser",
  "email": "newuser@example.com",
  "full_name": "New User",
  "password": "securepassword123",
  "position": "Developer",
  "role": "Requestor",
  "temporary_password": "temp123"
}
```

**Response:**
```json
{
  "message": "User created successfully",
  "user": {
    "id": 2,
    "username": "newuser",
    "email": "newuser@example.com",
    "full_name": "New User",
    "position": "Developer",
    "role": "Requestor",
    "is_active": true,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

### 3. Get User by ID

**GET** `/v1/users/{id}`

Retrieves a specific user by their ID.

**Response:**
```json
{
  "id": 1,
  "username": "admin",
  "email": "admin@example.com",
  "full_name": "System Administrator",
  "position": "IT Manager",
  "role": "Administrator",
  "is_active": true,
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z",
  "last_login": "2024-01-01T12:00:00Z"
}
```

### 4. Update User

**PUT** `/v1/users/{id}`

Updates user information including role changes.

**Request Body:**
```json
{
  "username": "updateduser",
  "email": "updated@example.com",
  "full_name": "Updated User",
  "position": "Senior Developer",
  "role": "Product Manager",
  "is_active": true
}
```

**Response:**
```json
{
  "message": "User updated successfully",
  "user": {
    "id": 2,
    "username": "updateduser",
    "email": "updated@example.com",
    "full_name": "Updated User",
    "position": "Senior Developer",
    "role": "Product Manager",
    "is_active": true,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T12:00:00Z"
  }
}
```

### 5. Delete User

**DELETE** `/v1/users/{id}`

Permanently deletes a user from the system.

**Response:**
```json
{
  "message": "User deleted successfully"
}
```

### 6. Search Users

**POST** `/v1/users/search`

Searches and filters users with pagination support.

**Request Body:**
```json
{
  "query": "john",
  "role": "Requestor",
  "is_active": true,
  "page": 1,
  "limit": 10
}
```

**Response:**
```json
{
  "users": [
    {
      "id": 3,
      "username": "john.doe",
      "email": "john@example.com",
      "full_name": "John Doe",
      "position": "Developer",
      "role": "Requestor",
      "is_active": true,
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "limit": 10,
  "total_pages": 1
}
```

### 7. Reset Password

**POST** `/v1/users/{id}/reset-password`

Resets a user's password and generates a temporary password.

**Response:**
```json
{
  "temporary_password": "TempPass123!",
  "message": "Password reset successfully. User must change password on next login."
}
```

### 8. Deactivate User

**POST** `/v1/users/{id}/deactivate`

Deactivates a user account and revokes all their refresh tokens.

**Request Body (Optional):**
```json
{
  "reason": "User left the company"
}
```

**Response:**
```json
{
  "message": "User deactivated successfully"
}
```

### 9. Export Users to Excel

**GET** `/v1/users/export/excel`

Exports all users to an Excel file.

**Response:**
- Content-Type: `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`
- Content-Disposition: `attachment; filename=users.xlsx`

## User Roles

The system supports four user roles with different permission levels:

1. **Requestor**: Can create and manage their own change requests
2. **Product Manager**: Can assess change requests and manage services
3. **Management**: Can approve change requests and access all features
4. **Administrator**: Full system access including user management

## Error Responses

All endpoints return appropriate HTTP status codes and error messages:

```json
{
  "error": "User not found"
}
```

Common status codes:
- `200 OK`: Success
- `201 Created`: User created successfully
- `400 Bad Request`: Invalid request data
- `401 Unauthorized`: Authentication required
- `403 Forbidden`: Insufficient permissions
- `404 Not Found`: User not found
- `500 Internal Server Error`: Server error

## Search Parameters

The search endpoint supports the following parameters:

- **query**: Search in username, email, or full name (case-insensitive)
- **role**: Filter by specific role
- **is_active**: Filter by active status (true/false)
- **page**: Page number for pagination (default: 1)
- **limit**: Number of results per page (default: 10, max: 100)

## Security Considerations

- All endpoints require administrator privileges
- Passwords are hashed using bcrypt
- Temporary passwords are generated securely
- User deactivation revokes all refresh tokens
- All operations are logged for audit purposes