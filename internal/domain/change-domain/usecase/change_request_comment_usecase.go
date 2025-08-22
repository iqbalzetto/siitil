package usecase

import (
	"fmt"
	"go-microservice-template/internal/domain/change-domain/dto"
	"go-microservice-template/internal/domain/change-domain/entity"
	"go-microservice-template/internal/domain/change-domain/repository"
)

type ChangeRequestCommentUsecase struct {
	CommentRepo repository.ChangeRequestCommentRepo
}

func NewChangeRequestCommentUsecase(commentRepo repository.ChangeRequestCommentRepo) *ChangeRequestCommentUsecase {
	return &ChangeRequestCommentUsecase{
		CommentRepo: commentRepo,
	}
}

func (u *ChangeRequestCommentUsecase) GetCommentsByChangeRequestID(changeRequestID int) ([]dto.ChangeRequestCommentResponse, error) {
	comments, err := u.CommentRepo.GetCommentsByChangeRequestID(changeRequestID)
	if err != nil {
		return nil, fmt.Errorf("failed to get comments: %v", err)
	}

	var responses []dto.ChangeRequestCommentResponse
	for _, comment := range comments {
		response := dto.ChangeRequestCommentResponse{
			ID:              comment.ID,
			ChangeRequestID: comment.ChangeRequestID,
			UserID:          comment.UserID,
			Message:         comment.Message,
			CreatedAt:       comment.CreatedAt,
		}
		responses = append(responses, response)
	}

	return responses, nil
}

func (u *ChangeRequestCommentUsecase) GetCommentByID(id int) (*dto.ChangeRequestCommentResponse, error) {
	comment, err := u.CommentRepo.GetCommentByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get comment: %v", err)
	}

	response := &dto.ChangeRequestCommentResponse{
		ID:              comment.ID,
		ChangeRequestID: comment.ChangeRequestID,
		UserID:          comment.UserID,
		Message:         comment.Message,
		CreatedAt:       comment.CreatedAt,
	}

	return response, nil
}

func (u *ChangeRequestCommentUsecase) CreateComment(request dto.CreateChangeRequestCommentRequest) (*dto.ChangeRequestCommentResponse, error) {
	// Validate input
	if request.Message == "" {
		return nil, fmt.Errorf("message is required")
	}
	if request.ChangeRequestID == 0 {
		return nil, fmt.Errorf("change request ID is required")
	}
	if request.UserID == 0 {
		return nil, fmt.Errorf("user ID is required")
	}

	comment := entity.ChangeRequestComment{
		ChangeRequestID: request.ChangeRequestID,
		UserID:          request.UserID,
		Message:         request.Message,
	}

	createdComment, err := u.CommentRepo.CreateComment(comment)
	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %v", err)
	}

	response := &dto.ChangeRequestCommentResponse{
		ID:              createdComment.ID,
		ChangeRequestID: createdComment.ChangeRequestID,
		UserID:          createdComment.UserID,
		Message:         createdComment.Message,
		CreatedAt:       createdComment.CreatedAt,
	}

	return response, nil
}

func (u *ChangeRequestCommentUsecase) UpdateComment(id int, request dto.UpdateChangeRequestCommentRequest) (*dto.ChangeRequestCommentResponse, error) {
	// Get existing comment
	existingComment, err := u.CommentRepo.GetCommentByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing comment: %v", err)
	}

	// Update message if provided
	if request.Message != nil && *request.Message != "" {
		existingComment.Message = *request.Message
	} else {
		return nil, fmt.Errorf("message is required")
	}

	updatedComment, err := u.CommentRepo.UpdateComment(id, *existingComment)
	if err != nil {
		return nil, fmt.Errorf("failed to update comment: %v", err)
	}

	response := &dto.ChangeRequestCommentResponse{
		ID:              updatedComment.ID,
		ChangeRequestID: updatedComment.ChangeRequestID,
		UserID:          updatedComment.UserID,
		Message:         updatedComment.Message,
		CreatedAt:       updatedComment.CreatedAt,
	}

	return response, nil
}

func (u *ChangeRequestCommentUsecase) DeleteComment(id int) error {
	err := u.CommentRepo.DeleteComment(id)
	if err != nil {
		return fmt.Errorf("failed to delete comment: %v", err)
	}

	return nil
}

func (u *ChangeRequestCommentUsecase) GetCommentsByUserID(userID int) ([]dto.ChangeRequestCommentResponse, error) {
	comments, err := u.CommentRepo.GetCommentsByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get comments: %v", err)
	}

	var responses []dto.ChangeRequestCommentResponse
	for _, comment := range comments {
		response := dto.ChangeRequestCommentResponse{
			ID:              comment.ID,
			ChangeRequestID: comment.ChangeRequestID,
			UserID:          comment.UserID,
			Message:         comment.Message,
			CreatedAt:       comment.CreatedAt,
		}
		responses = append(responses, response)
	}

	return responses, nil
}
