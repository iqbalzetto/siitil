package handler

import (
	"strconv"

	"go-microservice-template/internal/domain/change-domain/dto"
	"go-microservice-template/internal/domain/change-domain/usecase"
	res "go-microservice-template/pkg/response"

	"github.com/labstack/echo/v4"
)

type ChangeRequestCommentHandler struct {
	CommentUsecase *usecase.ChangeRequestCommentUsecase
}

func NewChangeRequestCommentHandler(commentUsecase *usecase.ChangeRequestCommentUsecase) *ChangeRequestCommentHandler {
	return &ChangeRequestCommentHandler{
		CommentUsecase: commentUsecase,
	}
}

func (h *ChangeRequestCommentHandler) GetCommentsByChangeRequestID(c echo.Context) error {
	changeRequestIDStr := c.Param("changeRequestId")
	changeRequestID, err := strconv.Atoi(changeRequestIDStr)
	if err != nil {
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid change request ID format"})
	}

	comments, err := h.CommentUsecase.GetCommentsByChangeRequestID(changeRequestID)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return res.JSON(c, res.StatusOK, comments)
}

func (h *ChangeRequestCommentHandler) GetCommentByID(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid ID format"})
	}

	comment, err := h.CommentUsecase.GetCommentByID(id)
	if err != nil {
		return res.JSON(c, res.StatusNotFound, map[string]string{"error": err.Error()})
	}

	return res.JSON(c, res.StatusOK, comment)
}

func (h *ChangeRequestCommentHandler) CreateComment(c echo.Context) error {
	var request dto.CreateChangeRequestCommentRequest
	if err := c.Bind(&request); err != nil {
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if err := c.Validate(&request); err != nil {
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	comment, err := h.CommentUsecase.CreateComment(request)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return res.JSON(c, res.StatusCreated, comment)
}

func (h *ChangeRequestCommentHandler) UpdateComment(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid ID format"})
	}

	var request dto.UpdateChangeRequestCommentRequest
	if err := c.Bind(&request); err != nil {
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	comment, err := h.CommentUsecase.UpdateComment(id, request)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return res.JSON(c, res.StatusOK, comment)
}

func (h *ChangeRequestCommentHandler) DeleteComment(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid ID format"})
	}

	err = h.CommentUsecase.DeleteComment(id)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return res.JSON(c, res.StatusOK, map[string]string{"message": "Comment deleted successfully"})
}

func (h *ChangeRequestCommentHandler) GetCommentsByUserID(c echo.Context) error {
	userIDStr := c.Param("userId")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid user ID format"})
	}

	comments, err := h.CommentUsecase.GetCommentsByUserID(userID)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return res.JSON(c, res.StatusOK, comments)
}
