package postgres

import (
	"database/sql"
	"fmt"
	"go-microservice-template/internal/domain/change-domain/entity"
)

type ChangeRequestCommentPostgresRepo struct {
	DB *sql.DB
}

func NewChangeRequestCommentRepository(db *sql.DB) *ChangeRequestCommentPostgresRepo {
	return &ChangeRequestCommentPostgresRepo{DB: db}
}

func (r *ChangeRequestCommentPostgresRepo) GetCommentsByChangeRequestID(changeRequestID int) ([]entity.ChangeRequestComment, error) {
	query := `
		SELECT id, change_request_id, user_id, message, created_at 
		FROM change_request_comments 
		WHERE change_request_id = $1 
		ORDER BY created_at ASC`

	rows, err := r.DB.Query(query, changeRequestID)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %v", err)
	}
	defer rows.Close()

	var comments []entity.ChangeRequestComment
	for rows.Next() {
		var comment entity.ChangeRequestComment
		err := rows.Scan(
			&comment.ID,
			&comment.ChangeRequestID,
			&comment.UserID,
			&comment.Message,
			&comment.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}
		comments = append(comments, comment)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %v", err)
	}

	return comments, nil
}

func (r *ChangeRequestCommentPostgresRepo) GetCommentByID(id int) (*entity.ChangeRequestComment, error) {
	query := `
		SELECT id, change_request_id, user_id, message, created_at 
		FROM change_request_comments 
		WHERE id = $1`

	var comment entity.ChangeRequestComment
	err := r.DB.QueryRow(query, id).Scan(
		&comment.ID,
		&comment.ChangeRequestID,
		&comment.UserID,
		&comment.Message,
		&comment.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("comment not found")
		}
		return nil, fmt.Errorf("failed to get comment: %v", err)
	}

	return &comment, nil
}

func (r *ChangeRequestCommentPostgresRepo) CreateComment(comment entity.ChangeRequestComment) (*entity.ChangeRequestComment, error) {
	query := `
		INSERT INTO change_request_comments (change_request_id, user_id, message) 
		VALUES ($1, $2, $3) 
		RETURNING id, change_request_id, user_id, message, created_at`

	var createdComment entity.ChangeRequestComment
	err := r.DB.QueryRow(
		query,
		comment.ChangeRequestID,
		comment.UserID,
		comment.Message,
	).Scan(
		&createdComment.ID,
		&createdComment.ChangeRequestID,
		&createdComment.UserID,
		&createdComment.Message,
		&createdComment.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %v", err)
	}

	return &createdComment, nil
}

func (r *ChangeRequestCommentPostgresRepo) UpdateComment(id int, comment entity.ChangeRequestComment) (*entity.ChangeRequestComment, error) {
	query := `
		UPDATE change_request_comments 
		SET message = $1 
		WHERE id = $2 
		RETURNING id, change_request_id, user_id, message, created_at`

	var updatedComment entity.ChangeRequestComment
	err := r.DB.QueryRow(query, comment.Message, id).Scan(
		&updatedComment.ID,
		&updatedComment.ChangeRequestID,
		&updatedComment.UserID,
		&updatedComment.Message,
		&updatedComment.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("comment not found")
		}
		return nil, fmt.Errorf("failed to update comment: %v", err)
	}

	return &updatedComment, nil
}

func (r *ChangeRequestCommentPostgresRepo) DeleteComment(id int) error {
	query := `DELETE FROM change_request_comments WHERE id = $1`

	result, err := r.DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete comment: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("comment not found")
	}

	return nil
}

func (r *ChangeRequestCommentPostgresRepo) GetCommentsByUserID(userID int) ([]entity.ChangeRequestComment, error) {
	query := `
		SELECT id, change_request_id, user_id, message, created_at 
		FROM change_request_comments 
		WHERE user_id = $1 
		ORDER BY created_at DESC`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %v", err)
	}
	defer rows.Close()

	var comments []entity.ChangeRequestComment
	for rows.Next() {
		var comment entity.ChangeRequestComment
		err := rows.Scan(
			&comment.ID,
			&comment.ChangeRequestID,
			&comment.UserID,
			&comment.Message,
			&comment.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}
		comments = append(comments, comment)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %v", err)
	}

	return comments, nil
}
