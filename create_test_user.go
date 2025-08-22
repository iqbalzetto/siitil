package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	// Database connection using the same credentials as the backend
	db, err := sql.Open("postgres", "postgresql://postgres:dbCorePassDev1234@localhost:5435/siitil?sslmode=disable")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Test the connection
	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	fmt.Println("✅ Connected to database")

	// Hash the password
	password := "admin123"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("Failed to hash password:", err)
	}

	fmt.Println("✅ Password hashed")

	// Insert test user
	query := `
		INSERT INTO users (username, email, full_name, password_hash, role, is_active, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (username) DO UPDATE SET
			email = EXCLUDED.email,
			full_name = EXCLUDED.full_name,
			password_hash = EXCLUDED.password_hash,
			role = EXCLUDED.role,
			is_active = EXCLUDED.is_active
		RETURNING id, username, role
	`

	var id int
	var username, role string
	err = db.QueryRow(query,
		"admin",
		"admin@siitil.com",
		"Administrator User",
		string(hashedPassword),
		"Administrator",
		true,
		time.Now(),
	).Scan(&id, &username, &role)

	if err != nil {
		log.Fatal("Failed to insert user:", err)
	}

	fmt.Printf("✅ Test user created/updated successfully!\n")
	fmt.Printf("ID: %d\n", id)
	fmt.Printf("Username: %s\n", username)
	fmt.Printf("Role: %s\n", role)
	fmt.Printf("Password: %s\n", password)
	fmt.Printf("\nYou can now login with:\n")
	fmt.Printf("Username: admin\n")
	fmt.Printf("Password: admin123\n")
}
