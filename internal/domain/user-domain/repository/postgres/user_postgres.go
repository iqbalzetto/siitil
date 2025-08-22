package postgres

import (
	"database/sql"
	"fmt"
	"strings"
	"go-microservice-template/internal/domain/user-domain/entity"
)

type UserPostgresRepo struct {
	DB *sql.DB
}

// NewUserRepository initializes the repository with a PostgreSQL connection.
func NewUserRepository(db *sql.DB) *UserPostgresRepo {
	return &UserPostgresRepo{DB: db}
}

func (u *UserPostgresRepo) GetAllUsers() ([]entity.User, error) {
	query := `SELECT id, username, email, full_name, password_hash, position, role, is_active, created_at, updated_at, last_login 
			  FROM users ORDER BY created_at DESC`
	rows, err := u.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []entity.User{}
	for rows.Next() {
		user := entity.User{}
		err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.FullName, &user.PasswordHash, 
			&user.Position, &user.Role, &user.IsActive, &user.CreatedAt, &user.UpdatedAt, &user.LastLogin)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

// create user in database
func (u *UserPostgresRepo) CreateUser(user entity.User) (*entity.User, error) {
	query := `INSERT INTO users (username, email, full_name, password_hash, position, role, is_active) 
			  VALUES ($1, $2, $3, $4, $5, $6, $7) 
			  RETURNING id, username, email, full_name, password_hash, position, role, is_active, created_at, updated_at, last_login`

	var createdUser entity.User
	err := u.DB.QueryRow(query, user.Username, user.Email, user.FullName, user.PasswordHash, 
		user.Position, user.Role, user.IsActive).
		Scan(&createdUser.ID, &createdUser.Username, &createdUser.Email, &createdUser.FullName, 
			&createdUser.PasswordHash, &createdUser.Position, &createdUser.Role, &createdUser.IsActive,
			&createdUser.CreatedAt, &createdUser.UpdatedAt, &createdUser.LastLogin)
	if err != nil {
		return nil, err
	}
	return &createdUser, nil
}

// update user in database
func (u *UserPostgresRepo) UpdateUser(id int, user entity.User) (*entity.User, error) {
	query := `UPDATE users SET username=$1, email=$2, full_name=$3, position=$4, role=$5, is_active=$6, updated_at=NOW() 
			  WHERE id=$7 
			  RETURNING id, username, email, full_name, password_hash, position, role, is_active, created_at, updated_at, last_login`

	var updatedUser entity.User
	err := u.DB.QueryRow(query, user.Username, user.Email, user.FullName, user.Position, 
		user.Role, user.IsActive, id).
		Scan(&updatedUser.ID, &updatedUser.Username, &updatedUser.Email, &updatedUser.FullName, 
			&updatedUser.PasswordHash, &updatedUser.Position, &updatedUser.Role, &updatedUser.IsActive,
			&updatedUser.CreatedAt, &updatedUser.UpdatedAt, &updatedUser.LastLogin)
	if err != nil {
		return nil, err
	}
	return &updatedUser, nil
}

// get user by id
func (u *UserPostgresRepo) GetUserByID(id int) (*entity.User, error) {
	query := `SELECT id, username, email, full_name, password_hash, position, role, is_active, created_at, updated_at, last_login 
			  FROM users WHERE id=$1`

	user := entity.User{}
	err := u.DB.QueryRow(query, id).Scan(&user.ID, &user.Username, &user.Email, &user.FullName, 
		&user.PasswordHash, &user.Position, &user.Role, &user.IsActive, &user.CreatedAt, 
		&user.UpdatedAt, &user.LastLogin)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// get user by email
func (u *UserPostgresRepo) GetUserByEmail(email string) (*entity.User, error) {
	query := `SELECT id, username, email, full_name, password_hash, position, role, is_active, created_at, updated_at, last_login 
			  FROM users WHERE email=$1`

	user := entity.User{}
	err := u.DB.QueryRow(query, email).Scan(&user.ID, &user.Username, &user.Email, &user.FullName, 
		&user.PasswordHash, &user.Position, &user.Role, &user.IsActive, &user.CreatedAt, 
		&user.UpdatedAt, &user.LastLogin)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// get user by username
func (u *UserPostgresRepo) GetUserByUsername(username string) (*entity.User, error) {
	query := `SELECT id, username, email, full_name, password_hash, position, role, is_active, created_at, updated_at, last_login 
			  FROM users WHERE username=$1`

	user := entity.User{}
	err := u.DB.QueryRow(query, username).Scan(&user.ID, &user.Username, &user.Email, &user.FullName, 
		&user.PasswordHash, &user.Position, &user.Role, &user.IsActive, &user.CreatedAt, 
		&user.UpdatedAt, &user.LastLogin)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// get user by username or email
func (u *UserPostgresRepo) GetUserByUsernameOrEmail(usernameOrEmail string) (*entity.User, error) {
	query := `SELECT id, username, email, full_name, password_hash, position, role, is_active, created_at, updated_at, last_login 
			  FROM users WHERE username=$1 OR email=$1`

	user := entity.User{}
	err := u.DB.QueryRow(query, usernameOrEmail).Scan(&user.ID, &user.Username, &user.Email, &user.FullName, 
		&user.PasswordHash, &user.Position, &user.Role, &user.IsActive, &user.CreatedAt, 
		&user.UpdatedAt, &user.LastLogin)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// update last login timestamp
func (u *UserPostgresRepo) UpdateLastLogin(id int) error {
	query := `UPDATE users SET last_login=NOW() WHERE id=$1`
	_, err := u.DB.Exec(query, id)
	return err
}

// deactivate user (soft delete)
func (u *UserPostgresRepo) DeactivateUser(id int) error {
	query := `UPDATE users SET is_active=false, updated_at=NOW() WHERE id=$1`
	_, err := u.DB.Exec(query, id)
	return err
}

// delete user by id (hard delete)
func (u *UserPostgresRepo) DeleteUser(id int) error {
	_, err := u.DB.Exec("DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return err
	}
	return nil
}

// Refresh Token Operations

// create refresh token
func (u *UserPostgresRepo) CreateRefreshToken(token entity.RefreshToken) (*entity.RefreshToken, error) {
	query := `INSERT INTO refresh_tokens (user_id, token, expires_at) 
			  VALUES ($1, $2, $3) 
			  RETURNING id, user_id, token, expires_at, created_at, is_revoked`

	var createdToken entity.RefreshToken
	err := u.DB.QueryRow(query, token.UserID, token.Token, token.ExpiresAt).
		Scan(&createdToken.ID, &createdToken.UserID, &createdToken.Token, 
			&createdToken.ExpiresAt, &createdToken.CreatedAt, &createdToken.IsRevoked)
	if err != nil {
		return nil, err
	}
	return &createdToken, nil
}

// get refresh token by token string
func (u *UserPostgresRepo) GetRefreshToken(token string) (*entity.RefreshToken, error) {
	query := `SELECT id, user_id, token, expires_at, created_at, is_revoked 
			  FROM refresh_tokens WHERE token=$1 AND is_revoked=false AND expires_at > NOW()`

	refreshToken := entity.RefreshToken{}
	err := u.DB.QueryRow(query, token).Scan(&refreshToken.ID, &refreshToken.UserID, 
		&refreshToken.Token, &refreshToken.ExpiresAt, &refreshToken.CreatedAt, &refreshToken.IsRevoked)
	if err != nil {
		return nil, err
	}
	return &refreshToken, nil
}

// revoke refresh token
func (u *UserPostgresRepo) RevokeRefreshToken(token string) error {
	query := `UPDATE refresh_tokens SET is_revoked=true WHERE token=$1`
	_, err := u.DB.Exec(query, token)
	return err
}

// revoke all refresh tokens for a user
func (u *UserPostgresRepo) RevokeAllUserRefreshTokens(userID int) error {
	query := `UPDATE refresh_tokens SET is_revoked=true WHERE user_id=$1`
	_, err := u.DB.Exec(query, userID)
	return err
}

// cleanup expired refresh tokens
func (u *UserPostgresRepo) CleanupExpiredRefreshTokens() error {
	query := `DELETE FROM refresh_tokens WHERE expires_at < NOW() OR is_revoked=true`
	_, err := u.DB.Exec(query)
	return err
}

// User Search and Filtering

// search users with filters and pagination
func (u *UserPostgresRepo) SearchUsers(query string, role string, isActive *bool, offset int, limit int) ([]entity.User, int, error) {
	// Build the WHERE clause dynamically
	whereConditions := []string{}
	args := []interface{}{}
	argIndex := 1

	// Add search query condition
	if query != "" {
		whereConditions = append(whereConditions, 
			"(username ILIKE $"+fmt.Sprintf("%d", argIndex)+" OR email ILIKE $"+fmt.Sprintf("%d", argIndex+1)+" OR full_name ILIKE $"+fmt.Sprintf("%d", argIndex+2)+")")
		searchPattern := "%" + query + "%"
		args = append(args, searchPattern, searchPattern, searchPattern)
		argIndex += 3
	}

	// Add role filter
	if role != "" {
		whereConditions = append(whereConditions, "role = $"+fmt.Sprintf("%d", argIndex))
		args = append(args, role)
		argIndex++
	}

	// Add active status filter
	if isActive != nil {
		whereConditions = append(whereConditions, "is_active = $"+fmt.Sprintf("%d", argIndex))
		args = append(args, *isActive)
		argIndex++
	}

	// Build WHERE clause
	whereClause := ""
	if len(whereConditions) > 0 {
		whereClause = "WHERE " + strings.Join(whereConditions, " AND ")
	}

	// Count total records
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM users %s`, whereClause)
	var total int
	err := u.DB.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get paginated results
	dataQuery := fmt.Sprintf(`
		SELECT id, username, email, full_name, password_hash, position, role, is_active, created_at, updated_at, last_login 
		FROM users %s 
		ORDER BY created_at DESC 
		LIMIT $%d OFFSET $%d`, 
		whereClause, argIndex, argIndex+1)
	
	args = append(args, limit, offset)

	rows, err := u.DB.Query(dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := []entity.User{}
	for rows.Next() {
		user := entity.User{}
		err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.FullName, &user.PasswordHash, 
			&user.Position, &user.Role, &user.IsActive, &user.CreatedAt, &user.UpdatedAt, &user.LastLogin)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}

	return users, total, nil
}

// Password Management

// update user password
func (u *UserPostgresRepo) UpdatePassword(id int, hashedPassword string) error {
	query := `UPDATE users SET password_hash=$1, updated_at=NOW() WHERE id=$2`
	_, err := u.DB.Exec(query, hashedPassword, id)
	return err
}
