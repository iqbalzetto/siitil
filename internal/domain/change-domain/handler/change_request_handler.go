package handler

import (
	"os"
	"strconv"

	"go-microservice-template/internal/domain/change-domain/dto"
	debugMiddleware "go-microservice-template/pkg/middleware"
	res "go-microservice-template/pkg/response"

	"github.com/labstack/echo/v4"
)

func (h *ChangeRequestHandler) GetAllChangeRequests(c echo.Context) error {
	changeRequests, err := h.ChangeRequestUsecase.GetAllChangeRequests()
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return res.JSON(c, res.StatusOK, changeRequests)
}

func (h *ChangeRequestHandler) GetChangeRequestByID(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid ID format"})
	}

	changeRequest, err := h.ChangeRequestUsecase.GetChangeRequestByID(id)
	if err != nil {
		return res.JSON(c, res.StatusNotFound, map[string]string{"error": err.Error()})
	}

	return res.JSON(c, res.StatusOK, changeRequest)
}

func (h *ChangeRequestHandler) GetChangeRequestsByServiceID(c echo.Context) error {
	serviceIDStr := c.Param("serviceId")
	serviceID, err := strconv.Atoi(serviceIDStr)
	if err != nil {
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid service ID format"})
	}

	changeRequests, err := h.ChangeRequestUsecase.GetChangeRequestsByServiceID(serviceID)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return res.JSON(c, res.StatusOK, changeRequests)
}

func (h *ChangeRequestHandler) GetChangeRequestsByOrganization(c echo.Context) error {
	organization := c.Param("organization")

	changeRequests, err := h.ChangeRequestUsecase.GetChangeRequestsByOrganization(organization)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return res.JSON(c, res.StatusOK, changeRequests)
}

func (h *ChangeRequestHandler) GetChangeRequestsByRiskLevel(c echo.Context) error {
	riskLevel := c.Param("riskLevel")

	changeRequests, err := h.ChangeRequestUsecase.GetChangeRequestsByRiskLevel(riskLevel)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return res.JSON(c, res.StatusOK, changeRequests)
}

func (h *ChangeRequestHandler) CreateChangeRequest(c echo.Context) error {
	// Initialize debug config
	debugMode := os.Getenv("DEBUG_MODE") == "true"
	debugConfig := debugMiddleware.DebugConfig{Enabled: debugMode}
	
	debugMiddleware.APIDebugLog(debugConfig, "CreateChangeRequest started", "ip:", c.RealIP())
	
	var request dto.CreateChangeRequestRequest
	if err := c.Bind(&request); err != nil {
		debugMiddleware.APIErrorLog(debugConfig, "Failed to bind request body", err, "ip:", c.RealIP())
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	debugMiddleware.APIDebugLog(debugConfig, "Request bound successfully", "change_title:", request.ChangeTitle, "service_id:", request.ServiceID)

	// if err := c.Validate(&request); err != nil {
	// 	return res.JSON(c, res.StatusBadRequest, map[string]string{"error": err.Error()})
	// }

	debugMiddleware.APIDebugLog(debugConfig, "Calling usecase CreateChangeRequest")
	changeRequest, err := h.ChangeRequestUsecase.CreateChangeRequest(request)
	if err != nil {
		debugMiddleware.APIErrorLog(debugConfig, "CreateChangeRequest usecase failed", err, "change_title:", request.ChangeTitle, "ip:", c.RealIP())
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	debugMiddleware.APIDebugLog(debugConfig, "CreateChangeRequest completed successfully", "id:", changeRequest.ID)
	return res.JSON(c, res.StatusCreated, changeRequest)
}

func (h *ChangeRequestHandler) UpdateChangeRequest(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid ID format"})
	}

	var request dto.UpdateChangeRequestRequest
	if err := c.Bind(&request); err != nil {
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	changeRequest, err := h.ChangeRequestUsecase.UpdateChangeRequest(id, request)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return res.JSON(c, res.StatusOK, changeRequest)
}

func (h *ChangeRequestHandler) DeleteChangeRequest(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid ID format"})
	}

	err = h.ChangeRequestUsecase.DeleteChangeRequest(id)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return res.JSON(c, res.StatusOK, map[string]string{"message": "Change request deleted successfully"})
}

func (h *ChangeRequestHandler) ApproveChangeRequest(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid ID format"})
	}

	var request dto.ApproveChangeRequestRequest
	if err := c.Bind(&request); err != nil {
		return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	changeRequest, err := h.ChangeRequestUsecase.ApproveChangeRequest(id, request.ApproveMessage)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return res.JSON(c, res.StatusOK, changeRequest)
}

func (h *ChangeRequestHandler) SearchChangeRequests(c echo.Context) error {
	var searchRequest dto.ChangeRequestSearchRequest

	// Parse query parameters
	if changeTitle := c.QueryParam("change_title"); changeTitle != "" {
		searchRequest.ChangeTitle = &changeTitle
	}
	if organization := c.QueryParam("organization"); organization != "" {
		searchRequest.Organization = &organization
	}
	if product := c.QueryParam("product"); product != "" {
		searchRequest.Product = &product
	}
	if riskLevel := c.QueryParam("risk_level"); riskLevel != "" {
		searchRequest.RiskLevel = &riskLevel
	}
	if requestorName := c.QueryParam("requestor_name"); requestorName != "" {
		searchRequest.RequestorName = &requestorName
	}
	if serviceIDStr := c.QueryParam("service_id"); serviceIDStr != "" {
		serviceID, err := strconv.Atoi(serviceIDStr)
		if err != nil {
			return res.JSON(c, res.StatusBadRequest, map[string]string{"error": "Invalid service ID format"})
		}
		searchRequest.ServiceID = &serviceID
	}

	changeRequests, err := h.ChangeRequestUsecase.SearchChangeRequests(searchRequest)
	if err != nil {
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return res.JSON(c, res.StatusOK, changeRequests)
}
