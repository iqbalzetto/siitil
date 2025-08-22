package auth

import (
	"go-microservice-template/internal/domain/user-domain/entity"
	"go-microservice-template/pkg/config"
	"testing"
)

func TestPasswordHashing(t *testing.T) {
	password := "testpassword123"
	
	// Test password hashing
	hashedPassword, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}
	
	// Test password verification
	if !CheckPasswordHash(password, hashedPassword) {
		t.Error("Password verification failed")
	}
	
	// Test wrong password
	if CheckPasswordHash("wrongpassword", hashedPassword) {
		t.Error("Wrong password should not verify")
	}
}

func TestPasswordStrengthValidation(t *testing.T) {
	tests := []struct {
		password string
		valid    bool
	}{
		{"short", false},
		{"validpassword123", true},
		{"", false},
		{"12345678", true}, // minimum length
	}
	
	for _, test := range tests {
		err := ValidatePasswordStrength(test.password)
		if test.valid && err != nil {
			t.Errorf("Password '%s' should be valid but got error: %v", test.password, err)
		}
		if !test.valid && err == nil {
			t.Errorf("Password '%s' should be invalid but no error returned", test.password)
		}
	}
}

func TestJWTTokenGeneration(t *testing.T) {
	// Create test JWT config
	jwtConfig := &config.JWTConfig{
		SecretKey:       "test-secret-key",
		ExpirationHours: 0.25, // 15 minutes
		RefreshHours:    168,  // 7 days
		Issuer:          "test-issuer",
		Algorithm:       "HS256",
	}
	
	jwtService := NewJWTService(jwtConfig)
	
	// Create test user
	user := &entity.User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
		Role:     "Requestor",
	}
	
	// Test token pair generation
	tokenPair, err := jwtService.GenerateTokenPair(user)
	if err != nil {
		t.Fatalf("Failed to generate token pair: %v", err)
	}
	
	if tokenPair.AccessToken == "" {
		t.Error("Access token should not be empty")
	}
	
	if tokenPair.RefreshToken == "" {
		t.Error("Refresh token should not be empty")
	}
	
	if tokenPair.ExpiresIn <= 0 {
		t.Error("ExpiresIn should be positive")
	}
	
	// Test token validation
	claims, err := jwtService.ValidateToken(tokenPair.AccessToken)
	if err != nil {
		t.Fatalf("Failed to validate token: %v", err)
	}
	
	if claims.UserID != user.ID {
		t.Errorf("Expected UserID %d, got %d", user.ID, claims.UserID)
	}
	
	if claims.Username != user.Username {
		t.Errorf("Expected Username %s, got %s", user.Username, claims.Username)
	}
	
	if claims.Role != user.Role {
		t.Errorf("Expected Role %s, got %s", user.Role, claims.Role)
	}
}

func TestJWTTokenValidation(t *testing.T) {
	jwtConfig := &config.JWTConfig{
		SecretKey:       "test-secret-key",
		ExpirationHours: 0.25,
		RefreshHours:    168,
		Issuer:          "test-issuer",
		Algorithm:       "HS256",
	}
	
	jwtService := NewJWTService(jwtConfig)
	
	// Test invalid token
	_, err := jwtService.ValidateToken("invalid.token.here")
	if err == nil {
		t.Error("Invalid token should return error")
	}
	
	// Test empty token
	_, err = jwtService.ValidateToken("")
	if err == nil {
		t.Error("Empty token should return error")
	}
}

func TestExtractTokenFromHeader(t *testing.T) {
	tests := []struct {
		header   string
		expected string
	}{
		{"Bearer token123", "token123"},
		{"Bearer ", ""},
		{"token123", ""},
		{"", ""},
		{"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9"},
	}
	
	for _, test := range tests {
		result := ExtractTokenFromHeader(test.header)
		if result != test.expected {
			t.Errorf("Expected '%s', got '%s' for header '%s'", test.expected, result, test.header)
		}
	}
}

func TestGenerateRandomPassword(t *testing.T) {
	// Test default length
	password, err := GenerateRandomPassword(12)
	if err != nil {
		t.Fatalf("Failed to generate random password: %v", err)
	}
	
	if len(password) != 12 {
		t.Errorf("Expected password length 12, got %d", len(password))
	}
	
	// Test minimum length enforcement
	shortPassword, err := GenerateRandomPassword(4)
	if err != nil {
		t.Fatalf("Failed to generate random password: %v", err)
	}
	
	if len(shortPassword) < 8 {
		t.Errorf("Password should be at least 8 characters, got %d", len(shortPassword))
	}
}