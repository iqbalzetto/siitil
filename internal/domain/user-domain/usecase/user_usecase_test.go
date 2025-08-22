package usecase

import (
	"context"
	"testing"
	"go-microservice-template/internal/domain/user-domain/dto"
	"go-microservice-template/internal/domain/user-domain/entity"
)

// MockUserRepo is a mock implementation of UserRepo for testing
type MockUserRepo struct {
	users map[int]*entity.User
	nextID int
}

func NewMockUserRepo() *MockUserRepo {
	return &MockUserRepo{
		users: make(map[int]*entity.User),
		nextID: 1,
	}
}

func (m *MockUserRepo) GetAllUsers() ([]entity.User, error) {
	var users []entity.User
	for _, user := range m.users {
		users = append(users, *user)
	}
	return users, nil
}

func (m *MockUserRepo) CreateUser(user entity.User) (*entity.User, error) {
	user.ID = m.nextID
	m.nextID++
	m.users[user.ID] = &user
	return &user, nil
}

func (m *MockUserRepo) UpdateUser(id int, user entity.User) (*entity.User, error) {
	if _, exists := m.users[id]; !exists {
		return nil, nil
	}
	user.ID = id
	m.users[id] = &user
	return &user, nil
}

func (m *MockUserRepo) GetUserByID(id int) (*entity.User, error) {
	if user, exists := m.users[id]; exists {
		return user, nil
	}
	return nil, nil
}

func (m *MockUserRepo) GetUserByEmail(email string) (*entity.User, error) {
	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, nil
}

func (m *MockUserRepo) GetUserByUsername(username string) (*entity.User, error) {
	for _, user := range m.users {
		if user.Username == username {
			return user, nil
		}
	}
	return nil, nil
}

func (m *MockUserRepo) GetUserByUsernameOrEmail(usernameOrEmail string) (*entity.User, error) {
	for _, user := range m.users {
		if user.Username == usernameOrEmail || user.Email == usernameOrEmail {
			return user, nil
		}
	}
	return nil, nil
}

func (m *MockUserRepo) UpdateLastLogin(id int) error {
	return nil
}

func (m *MockUserRepo) DeactivateUser(id int) error {
	if user, exists := m.users[id]; exists {
		user.IsActive = false
		return nil
	}
	return nil
}

func (m *MockUserRepo) DeleteUser(id int) error {
	delete(m.users, id)
	return nil
}

func (m *MockUserRepo) SearchUsers(query string, role string, isActive *bool, offset int, limit int) ([]entity.User, int, error) {
	var filteredUsers []entity.User
	
	for _, user := range m.users {
		// Apply filters
		if role != "" && user.Role != role {
			continue
		}
		if isActive != nil && user.IsActive != *isActive {
			continue
		}
		filteredUsers = append(filteredUsers, *user)
	}
	
	total := len(filteredUsers)
	
	// Apply pagination
	start := offset
	end := offset + limit
	if start > len(filteredUsers) {
		return []entity.User{}, total, nil
	}
	if end > len(filteredUsers) {
		end = len(filteredUsers)
	}
	
	return filteredUsers[start:end], total, nil
}

func (m *MockUserRepo) UpdatePassword(id int, hashedPassword string) error {
	if user, exists := m.users[id]; exists {
		user.PasswordHash = hashedPassword
		return nil
	}
	return nil
}

// Refresh token methods (not used in these tests)
func (m *MockUserRepo) CreateRefreshToken(token entity.RefreshToken) (*entity.RefreshToken, error) { return nil, nil }
func (m *MockUserRepo) GetRefreshToken(token string) (*entity.RefreshToken, error) { return nil, nil }
func (m *MockUserRepo) RevokeRefreshToken(token string) error { return nil }
func (m *MockUserRepo) RevokeAllUserRefreshTokens(userID int) error { return nil }
func (m *MockUserRepo) CleanupExpiredRefreshTokens() error { return nil }

func TestUserUsecase_CreateUser(t *testing.T) {
	mockRepo := NewMockUserRepo()
	usecase := NewUserUsecase(mockRepo, nil)
	
	req := dto.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		FullName: "Test User",
		Password: "password123",
		Role:     stringPtr("Requestor"),
	}
	
	user, err := usecase.CreateUser(context.Background(), req)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}
	
	if user.Username != req.Username {
		t.Errorf("Expected username %s, got %s", req.Username, user.Username)
	}
	
	if user.Email != req.Email {
		t.Errorf("Expected email %s, got %s", req.Email, user.Email)
	}
	
	if user.Role != *req.Role {
		t.Errorf("Expected role %s, got %s", *req.Role, user.Role)
	}
	
	if !user.IsActive {
		t.Error("New user should be active")
	}
}

func TestUserUsecase_SearchUsers(t *testing.T) {
	mockRepo := NewMockUserRepo()
	usecase := NewUserUsecase(mockRepo, nil)
	
	// Create test users
	users := []dto.CreateUserRequest{
		{Username: "admin1", Email: "admin1@example.com", FullName: "Admin One", Password: "pass123", Role: stringPtr("Administrator")},
		{Username: "user1", Email: "user1@example.com", FullName: "User One", Password: "pass123", Role: stringPtr("Requestor")},
		{Username: "user2", Email: "user2@example.com", FullName: "User Two", Password: "pass123", Role: stringPtr("Requestor")},
	}
	
	for _, userReq := range users {
		_, err := usecase.CreateUser(context.Background(), userReq)
		if err != nil {
			t.Fatalf("Failed to create test user: %v", err)
		}
	}
	
	// Test search by role
	searchReq := dto.UserSearchRequest{
		Role:  stringPtr("Requestor"),
		Page:  1,
		Limit: 10,
	}
	
	result, err := usecase.SearchUsers(context.Background(), searchReq)
	if err != nil {
		t.Fatalf("Failed to search users: %v", err)
	}
	
	if len(result.Users) != 2 {
		t.Errorf("Expected 2 requestor users, got %d", len(result.Users))
	}
	
	if result.Total != 2 {
		t.Errorf("Expected total 2, got %d", result.Total)
	}
}

func TestUserUsecase_ResetPassword(t *testing.T) {
	mockRepo := NewMockUserRepo()
	usecase := NewUserUsecase(mockRepo, nil)
	
	// Create a test user
	req := dto.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		FullName: "Test User",
		Password: "password123",
		Role:     stringPtr("Requestor"),
	}
	
	user, err := usecase.CreateUser(context.Background(), req)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}
	
	// Reset password
	tempPassword, err := usecase.ResetPassword(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("Failed to reset password: %v", err)
	}
	
	if tempPassword == "" {
		t.Error("Temporary password should not be empty")
	}
	
	if len(tempPassword) < 8 {
		t.Errorf("Temporary password should be at least 8 characters, got %d", len(tempPassword))
	}
}

func TestUserUsecase_DeactivateUserWithReason(t *testing.T) {
	mockRepo := NewMockUserRepo()
	usecase := NewUserUsecase(mockRepo, nil)
	
	// Create a test user
	req := dto.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		FullName: "Test User",
		Password: "password123",
		Role:     stringPtr("Requestor"),
	}
	
	user, err := usecase.CreateUser(context.Background(), req)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}
	
	// Deactivate user
	err = usecase.DeactivateUserWithReason(context.Background(), user.ID, "Test deactivation")
	if err != nil {
		t.Fatalf("Failed to deactivate user: %v", err)
	}
	
	// Verify user is deactivated
	updatedUser, err := usecase.GetUserByID(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("Failed to get user: %v", err)
	}
	
	if updatedUser.IsActive {
		t.Error("User should be deactivated")
	}
}

// Helper function to create string pointers
func stringPtr(s string) *string {
	return &s
}