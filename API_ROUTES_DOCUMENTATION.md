# API Routes and Permissions Configuration

## Overview
This document outlines all the configured API routes in the SIITIL application with their respective authentication and authorization requirements.

## Authentication Routes (`/v1/auth`)

### Public Routes (No Authentication Required)
- `POST /v1/auth/login` - User login with rate limiting
- `POST /v1/auth/refresh` - Token refresh with rate limiting

### Protected Routes (Authenticated Users)
- `POST /v1/auth/logout` - Logout current user
- `GET /v1/auth/me` - Get current user information
- `PUT /v1/auth/profile` - Update user profile
- `PUT /v1/auth/password` - Change user password

### Admin Routes (Management or Administrator Only)
- `POST /v1/auth/users/:id/reset-password` - Reset user password

## User Management Routes (`/v1/users`)

### Admin Only Routes (Administrator Role Required)
- `GET /v1/users` - List all users
- `POST /v1/users` - Create new user with role assignment
- `GET /v1/users/:id` - Get user details by ID
- `PUT /v1/users/:id` - Update user with role change capabilities
- `DELETE /v1/users/:id` - Delete user
- `POST /v1/users/search` - Search and filter users
- `POST /v1/users/:id/reset-password` - Reset user password
- `POST /v1/users/:id/deactivate` - Deactivate user
- `GET /v1/users/export/excel` - Export users to Excel

### Permission-Based Routes
- `POST /v1/users/:id/profile-picture` - Upload profile picture (Users can upload their own, Admins can upload for anyone)

## Service Catalog Routes (`/v1/services`)

### Read Access (All Authenticated Users)
- `GET /v1/services` - List all services
- `GET /v1/services/:id` - Get service details
- `GET /v1/services/code/:code` - Get service by code
- `GET /v1/services/category/:category` - Get services by category
- `POST /v1/services/search` - Search services

### Write Access (Product Manager, Management, Administrator)
- `POST /v1/services` - Create new service
- `PUT /v1/services/:id` - Update service
- `DELETE /v1/services/:id` - Delete service
- `GET /v1/services/export-to-excel` - Export services to Excel

## Change Request Routes (`/v1/change-requests`)

### Read Access (All Authenticated Users)
- `GET /v1/change-requests` - List all change requests
- `GET /v1/change-requests/:id` - Get change request details
- `GET /v1/change-requests/search` - Search change requests
- `GET /v1/change-requests/service/:serviceId` - Get change requests by service
- `GET /v1/change-requests/organization/:organization` - Get change requests by organization
- `GET /v1/change-requests/risk-level/:riskLevel` - Get change requests by risk level

### Create Access (All Authenticated Users)
- `POST /v1/change-requests` - Create new change request

### Update Access (Role-Based)
- `PUT /v1/change-requests/:id` - Update change request
  - **Administrator/Management**: Full access
  - **Product Manager**: Can update assessment fields
  - **Requestor**: Can update own requests in "Submitted" status

### Delete Access (Administrator Only)
- `DELETE /v1/change-requests/:id` - Delete change request

### Approval Access (Management or Administrator)
- `PUT /v1/change-requests/:id/approve` - Approve/reject change request

## Change Request Comments Routes (`/v1/change-request-comments`)

### All Authenticated Users
- `GET /v1/change-request-comments/change-request/:changeRequestId` - Get comments by change request
- `GET /v1/change-request-comments/:id` - Get comment details
- `POST /v1/change-request-comments` - Create comment
- `PUT /v1/change-request-comments/:id` - Update comment
- `DELETE /v1/change-request-comments/:id` - Delete comment
- `GET /v1/change-request-comments/user/:userId` - Get comments by user

## Notification Routes (`/v1/notifications`)

### Read Access (All Authenticated Users)
- `GET /v1/notifications` - List all notifications
- `GET /v1/notifications/:id` - Get notification details
- `GET /v1/notifications/user/:userId` - Get notifications by user ID
- `PATCH /v1/notifications/:id/read` - Mark notification as read

### Write Access (Product Manager, Management, Administrator)
- `POST /v1/notifications` - Create notification
- `PUT /v1/notifications/:id` - Update notification
- `GET /v1/notifications/export-to-excel` - Export notifications to Excel

### Delete Access (Management, Administrator)
- `DELETE /v1/notifications/:id` - Delete notification

## Security Features

### Authentication Middleware
- All protected routes require valid JWT tokens
- Authentication middleware validates tokens and extracts user information
- Rate limiting applied to login and refresh endpoints

### Authorization Middleware
- Role-based access control for all endpoints
- Permission validation based on user roles
- Comprehensive logging for security audit trails

### Security Headers
- CORS middleware configured for frontend integration
- Security headers middleware for additional protection
- Request logging for monitoring and debugging

## Role Permissions Summary

### Requestor
- ✅ Read: Change requests, Services, Notifications
- ✅ Create: Change requests, Comments
- ✅ Update: Own change requests (limited), Comments
- ✅ Profile: Update own profile, change password

### Product Manager
- ✅ All Requestor permissions
- ✅ Create/Update: Services, Notifications
- ✅ Update: Assessment fields in change requests
- ✅ Full service catalog management

### Management
- ✅ All Product Manager permissions
- ✅ Approve/Reject: Change requests
- ✅ Delete: Notifications
- ✅ Full change request management

### Administrator
- ✅ All Management permissions
- ✅ User Management: Full CRUD operations
- ✅ System Administration: Password resets, user deactivation
- ✅ Delete: Change requests, All system entities

## Implementation Status

✅ **COMPLETED**: All authentication routes with proper middleware
✅ **COMPLETED**: All user management routes with admin restrictions  
✅ **COMPLETED**: Service catalog routes with role-based permissions
✅ **COMPLETED**: Change request routes with comprehensive role-based access
✅ **COMPLETED**: Notification routes with proper authorization
✅ **COMPLETED**: Comment system with authentication
✅ **COMPLETED**: Security middleware integration across all domains
