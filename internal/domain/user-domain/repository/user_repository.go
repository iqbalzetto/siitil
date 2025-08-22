package repository

import (
	"go-microservice-template/internal/domain/user-domain/entity"
)

type UserRepo interface {
	GetAllUsers() ([]entity.User, error)
	CreateUser(user entity.User) (*entity.User, error)
	UpdateUser(id int, user entity.User) (*entity.User, error)
	GetUserByID(id int) (*entity.User, error)
	GetUserByEmail(email string) (*entity.User, error)
	GetUserByUsername(username string) (*entity.User, error)
	GetUserByUsernameOrEmail(usernameOrEmail string) (*entity.User, error)
	UpdateLastLogin(id int) error
	DeactivateUser(id int) error
	DeleteUser(id int) error
	
	// User search and filtering
	SearchUsers(query string, role string, isActive *bool, offset int, limit int) ([]entity.User, int, error)
	
	// Password management
	UpdatePassword(id int, hashedPassword string) error
	
	// Refresh token operations
	CreateRefreshToken(token entity.RefreshToken) (*entity.RefreshToken, error)
	GetRefreshToken(token string) (*entity.RefreshToken, error)
	RevokeRefreshToken(token string) error
	RevokeAllUserRefreshTokens(userID int) error
	CleanupExpiredRefreshTokens() error
}
