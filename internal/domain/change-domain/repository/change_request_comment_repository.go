package repository

import "go-microservice-template/internal/domain/change-domain/entity"

type ChangeRequestCommentRepo interface {
	GetCommentsByChangeRequestID(changeRequestID int) ([]entity.ChangeRequestComment, error)
	GetCommentByID(id int) (*entity.ChangeRequestComment, error)
	CreateComment(comment entity.ChangeRequestComment) (*entity.ChangeRequestComment, error)
	UpdateComment(id int, comment entity.ChangeRequestComment) (*entity.ChangeRequestComment, error)
	DeleteComment(id int) error
	GetCommentsByUserID(userID int) ([]entity.ChangeRequestComment, error)
}
