package handler

import (
	"database/sql"
	"errors"
	"go-microservice-template/internal/domain/service-domain/dto"
	"go-microservice-template/internal/domain/service-domain/usecase"
	res "go-microservice-template/pkg/response"
	"log"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type ServiceHandler struct {
	serviceUsecase *usecase.ServiceUsecase
}

func NewServiceHandler(serviceUsecase *usecase.ServiceUsecase) *ServiceHandler {
	return &ServiceHandler{serviceUsecase: serviceUsecase}
}

func (h *ServiceHandler) GetAllServices(c echo.Context) error {
	services, err := h.serviceUsecase.GetAllServices(c.Request().Context())
	if err != nil {
		log.Println(err)
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	if services == nil {
		return res.JSON(c, res.StatusNotFound, nil)
	}

	// Convert to response format
	var responses []dto.ServiceResponse
	for _, service := range services {
		response := dto.ServiceResponse{
			ID:               service.ID,
			ServiceName:      service.ServiceName,
			ServiceCode:      service.ServiceCode,
			Product:          service.Product,
			Description:      service.Description,
			Category:         service.Category,
			SlaType:          service.SlaType,
			ServiceOwner:     service.ServiceOwner,
			Status:           service.Status,
			Dependencies:     service.Dependencies,
			RequestProcedure: service.RequestProcedure,
			Updates:          service.Updates,
			Organization:     service.Organization,
			CreatedAt:        service.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
		if service.UpdatedAt != nil {
			updatedAt := service.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
			response.UpdatedAt = &updatedAt
		}
		responses = append(responses, response)
	}

	return res.JSON(c, res.StatusOK, responses)
}

func (h *ServiceHandler) GetServiceByID(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid service ID"})
	}

	service, err := h.serviceUsecase.GetServiceByID(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Service not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Convert to response format
	response := dto.ServiceResponse{
		ID:               service.ID,
		ServiceName:      service.ServiceName,
		ServiceCode:      service.ServiceCode,
		Product:          service.Product,
		Description:      service.Description,
		Category:         service.Category,
		SlaType:          service.SlaType,
		ServiceOwner:     service.ServiceOwner,
		Status:           service.Status,
		Dependencies:     service.Dependencies,
		RequestProcedure: service.RequestProcedure,
		Updates:          service.Updates,
		Organization:     service.Organization,
		CreatedAt:        service.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if service.UpdatedAt != nil {
		updatedAt := service.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
		response.UpdatedAt = &updatedAt
	}

	return c.JSON(http.StatusOK, response)
}

func (h *ServiceHandler) GetServiceByCode(c echo.Context) error {
	serviceCode := c.Param("code")
	if serviceCode == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Service code is required"})
	}

	service, err := h.serviceUsecase.GetServiceByCode(c.Request().Context(), serviceCode)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Service not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Convert to response format
	response := dto.ServiceResponse{
		ID:               service.ID,
		ServiceName:      service.ServiceName,
		ServiceCode:      service.ServiceCode,
		Product:          service.Product,
		Description:      service.Description,
		Category:         service.Category,
		SlaType:          service.SlaType,
		ServiceOwner:     service.ServiceOwner,
		Status:           service.Status,
		Dependencies:     service.Dependencies,
		RequestProcedure: service.RequestProcedure,
		Updates:          service.Updates,
		Organization:     service.Organization,
		CreatedAt:        service.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if service.UpdatedAt != nil {
		updatedAt := service.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
		response.UpdatedAt = &updatedAt
	}

	return c.JSON(http.StatusOK, response)
}

func (h *ServiceHandler) GetServicesByCategory(c echo.Context) error {
	category := c.Param("category")
	if category == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Category is required"})
	}

	services, err := h.serviceUsecase.GetServicesByCategory(c.Request().Context(), category)
	if err != nil {
		log.Println(err)
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Convert to response format
	var responses []dto.ServiceResponse
	for _, service := range services {
		response := dto.ServiceResponse{
			ID:               service.ID,
			ServiceName:      service.ServiceName,
			ServiceCode:      service.ServiceCode,
			Product:          service.Product,
			Description:      service.Description,
			Category:         service.Category,
			SlaType:          service.SlaType,
			ServiceOwner:     service.ServiceOwner,
			Status:           service.Status,
			Dependencies:     service.Dependencies,
			RequestProcedure: service.RequestProcedure,
			Updates:          service.Updates,
			Organization:     service.Organization,
			CreatedAt:        service.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
		if service.UpdatedAt != nil {
			updatedAt := service.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
			response.UpdatedAt = &updatedAt
		}
		responses = append(responses, response)
	}

	return res.JSON(c, res.StatusOK, responses)
}

func (h *ServiceHandler) CreateService(c echo.Context) error {
	var req dto.CreateServiceRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	service, err := h.serviceUsecase.CreateService(c.Request().Context(), req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Convert to response format
	response := dto.ServiceResponse{
		ID:               service.ID,
		ServiceName:      service.ServiceName,
		ServiceCode:      service.ServiceCode,
		Product:          service.Product,
		Description:      service.Description,
		Category:         service.Category,
		SlaType:          service.SlaType,
		ServiceOwner:     service.ServiceOwner,
		Status:           service.Status,
		Dependencies:     service.Dependencies,
		RequestProcedure: service.RequestProcedure,
		Updates:          service.Updates,
		Organization:     service.Organization,
		CreatedAt:        service.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if service.UpdatedAt != nil {
		updatedAt := service.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
		response.UpdatedAt = &updatedAt
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"data":    response,
		"status":  "success",
		"message": "Service created successfully",
	})
}

func (h *ServiceHandler) UpdateService(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid service ID"})
	}

	var req dto.UpdateServiceRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	service, err := h.serviceUsecase.UpdateService(c.Request().Context(), id, req)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Service not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Convert to response format
	response := dto.ServiceResponse{
		ID:               service.ID,
		ServiceName:      service.ServiceName,
		ServiceCode:      service.ServiceCode,
		Product:          service.Product,
		Description:      service.Description,
		Category:         service.Category,
		SlaType:          service.SlaType,
		ServiceOwner:     service.ServiceOwner,
		Status:           service.Status,
		Dependencies:     service.Dependencies,
		RequestProcedure: service.RequestProcedure,
		Updates:          service.Updates,
		Organization:     service.Organization,
		CreatedAt:        service.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if service.UpdatedAt != nil {
		updatedAt := service.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
		response.UpdatedAt = &updatedAt
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":    response,
		"status":  "success",
		"message": "Service updated successfully",
	})
}

func (h *ServiceHandler) DeleteService(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid service ID"})
	}

	if err := h.serviceUsecase.DeleteService(c.Request().Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Service not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Service deleted successfully"})
}

func (h *ServiceHandler) SearchServices(c echo.Context) error {
	var req dto.ServiceSearchRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	services, err := h.serviceUsecase.SearchServices(c.Request().Context(), req)
	if err != nil {
		log.Println(err)
		return res.JSON(c, res.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Convert to response format
	var responses []dto.ServiceResponse
	for _, service := range services {
		response := dto.ServiceResponse{
			ID:               service.ID,
			ServiceName:      service.ServiceName,
			ServiceCode:      service.ServiceCode,
			Product:          service.Product,
			Description:      service.Description,
			Category:         service.Category,
			SlaType:          service.SlaType,
			ServiceOwner:     service.ServiceOwner,
			Status:           service.Status,
			Dependencies:     service.Dependencies,
			RequestProcedure: service.RequestProcedure,
			Updates:          service.Updates,
			Organization:     service.Organization,
			CreatedAt:        service.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
		if service.UpdatedAt != nil {
			updatedAt := service.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
			response.UpdatedAt = &updatedAt
		}
		responses = append(responses, response)
	}

	return res.JSON(c, res.StatusOK, responses)
}

func (h *ServiceHandler) ExportToExcel(c echo.Context) error {
	services, err := h.serviceUsecase.ExportToExcel(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	if services == nil {
		return c.JSON(http.StatusNotFound, nil)
	}

	// Set response headers
	c.Response().Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Response().Header().Set("Content-Disposition", "attachment; filename=services.xlsx")

	// Send file
	return c.Blob(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", services.Bytes())
}
