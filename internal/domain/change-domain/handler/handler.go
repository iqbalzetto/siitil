package handler

import (
	"go-microservice-template/internal/domain/change-domain/usecase"
)

type ChangeRequestHandler struct {
	ChangeRequestUsecase *usecase.ChangeRequestUsecase
}

type ChangeRequestDomainHandlers struct {
	ChangeRequestHandler        *ChangeRequestHandler
	ChangeRequestCommentHandler *ChangeRequestCommentHandler
}

func NewChangeRequestHandler(changeRequestUsecase *usecase.ChangeRequestUsecase) *ChangeRequestHandler {
	return &ChangeRequestHandler{
		ChangeRequestUsecase: changeRequestUsecase,
	}
}
