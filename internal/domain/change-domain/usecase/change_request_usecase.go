package usecase

import (
	"fmt"
	"go-microservice-template/internal/domain/change-domain/dto"
	"go-microservice-template/internal/domain/change-domain/entity"
	"go-microservice-template/internal/domain/change-domain/repository"
)

type ChangeRequestUsecase struct {
	ChangeRequestRepo repository.ChangeRequestRepo
}

func NewChangeRequestUsecase(changeRequestRepo repository.ChangeRequestRepo) *ChangeRequestUsecase {
	return &ChangeRequestUsecase{
		ChangeRequestRepo: changeRequestRepo,
	}
}

func (u *ChangeRequestUsecase) GetAllChangeRequests() ([]dto.ChangeRequestResponse, error) {
	changeRequests, err := u.ChangeRequestRepo.GetAllChangeRequests()
	if err != nil {
		return nil, fmt.Errorf("failed to get change requests: %v", err)
	}

	var responses []dto.ChangeRequestResponse
	for _, changeRequest := range changeRequests {
		response := dto.ChangeRequestResponse{
			ID:                    changeRequest.ID,
			ChangeTitle:           changeRequest.ChangeTitle,
			Organization:          changeRequest.Organization,
			Product:               changeRequest.Product,
			ServiceID:             changeRequest.ServiceID,
			RequestorName:         changeRequest.RequestorName,
			RequestorContact:      changeRequest.RequestorContact,
			RequestorOrganization: changeRequest.RequestorOrganization,
			Description:           changeRequest.Description,
			Justification:         changeRequest.Justification,
			Attachment:            changeRequest.Attachment,
			RiskDescription:       changeRequest.RiskDescription,
			RiskLevel:             changeRequest.RiskLevel,
			ImpactDescription:     changeRequest.ImpactDescription,
			ImpactedServices:      changeRequest.ImpactedServices,
			Approvers:             changeRequest.Approvers,
			ApproveMessage:        changeRequest.ApproveMessage,
			CreatedAt:             changeRequest.CreatedAt,
			UpdatedAt:             changeRequest.UpdatedAt,
		}
		responses = append(responses, response)
	}

	return responses, nil
}

func (u *ChangeRequestUsecase) GetChangeRequestByID(id int) (*dto.ChangeRequestResponse, error) {
	changeRequest, err := u.ChangeRequestRepo.GetChangeRequestByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get change request: %v", err)
	}

	response := &dto.ChangeRequestResponse{
		ID:                    changeRequest.ID,
		ChangeTitle:           changeRequest.ChangeTitle,
		Organization:          changeRequest.Organization,
		Product:               changeRequest.Product,
		ServiceID:             changeRequest.ServiceID,
		RequestorName:         changeRequest.RequestorName,
		RequestorContact:      changeRequest.RequestorContact,
		RequestorOrganization: changeRequest.RequestorOrganization,
		Description:           changeRequest.Description,
		Justification:         changeRequest.Justification,
		Attachment:            changeRequest.Attachment,
		RiskDescription:       changeRequest.RiskDescription,
		RiskLevel:             changeRequest.RiskLevel,
		ImpactDescription:     changeRequest.ImpactDescription,
		ImpactedServices:      changeRequest.ImpactedServices,
		Approvers:             changeRequest.Approvers,
		ApproveMessage:        changeRequest.ApproveMessage,
		CreatedAt:             changeRequest.CreatedAt,
		UpdatedAt:             changeRequest.UpdatedAt,
	}

	return response, nil
}

func (u *ChangeRequestUsecase) GetChangeRequestsByServiceID(serviceID int) ([]dto.ChangeRequestResponse, error) {
	changeRequests, err := u.ChangeRequestRepo.GetChangeRequestsByServiceID(serviceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get change requests: %v", err)
	}

	var responses []dto.ChangeRequestResponse
	for _, changeRequest := range changeRequests {
		response := dto.ChangeRequestResponse{
			ID:                    changeRequest.ID,
			ChangeTitle:           changeRequest.ChangeTitle,
			Organization:          changeRequest.Organization,
			Product:               changeRequest.Product,
			ServiceID:             changeRequest.ServiceID,
			RequestorName:         changeRequest.RequestorName,
			RequestorContact:      changeRequest.RequestorContact,
			RequestorOrganization: changeRequest.RequestorOrganization,
			Description:           changeRequest.Description,
			Justification:         changeRequest.Justification,
			Attachment:            changeRequest.Attachment,
			RiskDescription:       changeRequest.RiskDescription,
			RiskLevel:             changeRequest.RiskLevel,
			ImpactDescription:     changeRequest.ImpactDescription,
			ImpactedServices:      changeRequest.ImpactedServices,
			Approvers:             changeRequest.Approvers,
			ApproveMessage:        changeRequest.ApproveMessage,
			CreatedAt:             changeRequest.CreatedAt,
			UpdatedAt:             changeRequest.UpdatedAt,
		}
		responses = append(responses, response)
	}

	return responses, nil
}

func (u *ChangeRequestUsecase) GetChangeRequestsByOrganization(organization string) ([]dto.ChangeRequestResponse, error) {
	changeRequests, err := u.ChangeRequestRepo.GetChangeRequestsByOrganization(organization)
	if err != nil {
		return nil, fmt.Errorf("failed to get change requests: %v", err)
	}

	var responses []dto.ChangeRequestResponse
	for _, changeRequest := range changeRequests {
		response := dto.ChangeRequestResponse{
			ID:                    changeRequest.ID,
			ChangeTitle:           changeRequest.ChangeTitle,
			Organization:          changeRequest.Organization,
			Product:               changeRequest.Product,
			ServiceID:             changeRequest.ServiceID,
			RequestorName:         changeRequest.RequestorName,
			RequestorContact:      changeRequest.RequestorContact,
			RequestorOrganization: changeRequest.RequestorOrganization,
			Description:           changeRequest.Description,
			Justification:         changeRequest.Justification,
			Attachment:            changeRequest.Attachment,
			RiskDescription:       changeRequest.RiskDescription,
			RiskLevel:             changeRequest.RiskLevel,
			ImpactDescription:     changeRequest.ImpactDescription,
			ImpactedServices:      changeRequest.ImpactedServices,
			Approvers:             changeRequest.Approvers,
			ApproveMessage:        changeRequest.ApproveMessage,
			CreatedAt:             changeRequest.CreatedAt,
			UpdatedAt:             changeRequest.UpdatedAt,
		}
		responses = append(responses, response)
	}

	return responses, nil
}

func (u *ChangeRequestUsecase) GetChangeRequestsByRiskLevel(riskLevel string) ([]dto.ChangeRequestResponse, error) {
	changeRequests, err := u.ChangeRequestRepo.GetChangeRequestsByRiskLevel(riskLevel)
	if err != nil {
		return nil, fmt.Errorf("failed to get change requests: %v", err)
	}

	var responses []dto.ChangeRequestResponse
	for _, changeRequest := range changeRequests {
		response := dto.ChangeRequestResponse{
			ID:                    changeRequest.ID,
			ChangeTitle:           changeRequest.ChangeTitle,
			Organization:          changeRequest.Organization,
			Product:               changeRequest.Product,
			ServiceID:             changeRequest.ServiceID,
			RequestorName:         changeRequest.RequestorName,
			RequestorContact:      changeRequest.RequestorContact,
			RequestorOrganization: changeRequest.RequestorOrganization,
			Description:           changeRequest.Description,
			Justification:         changeRequest.Justification,
			Attachment:            changeRequest.Attachment,
			RiskDescription:       changeRequest.RiskDescription,
			RiskLevel:             changeRequest.RiskLevel,
			ImpactDescription:     changeRequest.ImpactDescription,
			ImpactedServices:      changeRequest.ImpactedServices,
			Approvers:             changeRequest.Approvers,
			ApproveMessage:        changeRequest.ApproveMessage,
			CreatedAt:             changeRequest.CreatedAt,
			UpdatedAt:             changeRequest.UpdatedAt,
		}
		responses = append(responses, response)
	}

	return responses, nil
}

func (u *ChangeRequestUsecase) CreateChangeRequest(request dto.CreateChangeRequestRequest) (*dto.ChangeRequestResponse, error) {
	// Validate input
	if request.ChangeTitle == "" {
		return nil, fmt.Errorf("change title is required")
	}
	if request.Organization == nil || *request.Organization == "" {
		return nil, fmt.Errorf("organization is required")
	}
	if request.ServiceID == nil {
		return nil, fmt.Errorf("service ID is required")
	}
	if request.RequestorName == nil || *request.RequestorName == "" {
		return nil, fmt.Errorf("requestor name is required")
	}
	if request.Description == nil || *request.Description == "" {
		return nil, fmt.Errorf("description is required")
	}
	
	// Make risk_level optional with default value
	if request.RiskLevel == nil {
		defaultRiskLevel := "Medium"
		request.RiskLevel = &defaultRiskLevel
	}

	// Validate risk level
	validRiskLevels := map[string]bool{
		"Low":      true,
		"Medium":   true,
		"High":     true,
		"Critical": true,
	}
	if !validRiskLevels[*request.RiskLevel] {
		return nil, fmt.Errorf("invalid risk level: must be Low, Medium, High, or Critical")
	}

	changeRequest := entity.ChangeRequest{
		ChangeTitle:           request.ChangeTitle,
		Organization:          request.Organization,
		Product:               request.Product,
		ServiceID:             request.ServiceID,
		RequestorName:         request.RequestorName,
		RequestorContact:      request.RequestorContact,
		RequestorOrganization: request.RequestorOrganization,
		Description:           request.Description,
		Justification:         request.Justification,
		Attachment:            request.Attachment,
		RiskDescription:       request.RiskDescription,
		RiskLevel:             request.RiskLevel,
		ImpactDescription:     request.ImpactDescription,
		ImpactedServices:      request.ImpactedServices,
		Approvers:             request.Approvers,
		ApproveMessage:        nil, // Initially null
	}

	createdChangeRequest, err := u.ChangeRequestRepo.CreateChangeRequest(changeRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to create change request: %v", err)
	}

	response := &dto.ChangeRequestResponse{
		ID:                    createdChangeRequest.ID,
		ChangeTitle:           createdChangeRequest.ChangeTitle,
		Organization:          createdChangeRequest.Organization,
		Product:               createdChangeRequest.Product,
		ServiceID:             createdChangeRequest.ServiceID,
		RequestorName:         createdChangeRequest.RequestorName,
		RequestorContact:      createdChangeRequest.RequestorContact,
		RequestorOrganization: createdChangeRequest.RequestorOrganization,
		Description:           createdChangeRequest.Description,
		Justification:         createdChangeRequest.Justification,
		Attachment:            createdChangeRequest.Attachment,
		RiskDescription:       createdChangeRequest.RiskDescription,
		RiskLevel:             createdChangeRequest.RiskLevel,
		ImpactDescription:     createdChangeRequest.ImpactDescription,
		ImpactedServices:      createdChangeRequest.ImpactedServices,
		Approvers:             createdChangeRequest.Approvers,
		ApproveMessage:        createdChangeRequest.ApproveMessage,
		CreatedAt:             createdChangeRequest.CreatedAt,
		UpdatedAt:             createdChangeRequest.UpdatedAt,
	}

	return response, nil
}

func (u *ChangeRequestUsecase) UpdateChangeRequest(id int, request dto.UpdateChangeRequestRequest) (*dto.ChangeRequestResponse, error) {
	// Get existing change request
	existingChangeRequest, err := u.ChangeRequestRepo.GetChangeRequestByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing change request: %v", err)
	}

	// Update fields that are provided
	if request.ChangeTitle != nil {
		existingChangeRequest.ChangeTitle = *request.ChangeTitle
	}
	if request.Organization != nil {
		existingChangeRequest.Organization = request.Organization
	}
	if request.Product != nil {
		existingChangeRequest.Product = request.Product
	}
	if request.ServiceID != nil {
		existingChangeRequest.ServiceID = request.ServiceID
	}
	if request.RequestorName != nil {
		existingChangeRequest.RequestorName = request.RequestorName
	}
	if request.RequestorContact != nil {
		existingChangeRequest.RequestorContact = request.RequestorContact
	}
	if request.RequestorOrganization != nil {
		existingChangeRequest.RequestorOrganization = request.RequestorOrganization
	}
	if request.Description != nil {
		existingChangeRequest.Description = request.Description
	}
	if request.Justification != nil {
		existingChangeRequest.Justification = request.Justification
	}
	if request.Attachment != nil {
		existingChangeRequest.Attachment = request.Attachment
	}
	if request.RiskDescription != nil {
		existingChangeRequest.RiskDescription = request.RiskDescription
	}
	if request.RiskLevel != nil {
		// Validate risk level
		validRiskLevels := map[string]bool{
			"Low":      true,
			"Medium":   true,
			"High":     true,
			"Critical": true,
		}
		if !validRiskLevels[*request.RiskLevel] {
			return nil, fmt.Errorf("invalid risk level: must be Low, Medium, High, or Critical")
		}
		existingChangeRequest.RiskLevel = request.RiskLevel
	}
	if request.ImpactDescription != nil {
		existingChangeRequest.ImpactDescription = request.ImpactDescription
	}
	if request.ImpactedServices != nil {
		existingChangeRequest.ImpactedServices = request.ImpactedServices
	}
	if request.Approvers != nil {
		existingChangeRequest.Approvers = request.Approvers
	}

	updatedChangeRequest, err := u.ChangeRequestRepo.UpdateChangeRequest(id, *existingChangeRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to update change request: %v", err)
	}

	response := &dto.ChangeRequestResponse{
		ID:                    updatedChangeRequest.ID,
		ChangeTitle:           updatedChangeRequest.ChangeTitle,
		Organization:          updatedChangeRequest.Organization,
		Product:               updatedChangeRequest.Product,
		ServiceID:             updatedChangeRequest.ServiceID,
		RequestorName:         updatedChangeRequest.RequestorName,
		RequestorContact:      updatedChangeRequest.RequestorContact,
		RequestorOrganization: updatedChangeRequest.RequestorOrganization,
		Description:           updatedChangeRequest.Description,
		Justification:         updatedChangeRequest.Justification,
		Attachment:            updatedChangeRequest.Attachment,
		RiskDescription:       updatedChangeRequest.RiskDescription,
		RiskLevel:             updatedChangeRequest.RiskLevel,
		ImpactDescription:     updatedChangeRequest.ImpactDescription,
		ImpactedServices:      updatedChangeRequest.ImpactedServices,
		Approvers:             updatedChangeRequest.Approvers,
		ApproveMessage:        updatedChangeRequest.ApproveMessage,
		CreatedAt:             updatedChangeRequest.CreatedAt,
		UpdatedAt:             updatedChangeRequest.UpdatedAt,
	}

	return response, nil
}

func (u *ChangeRequestUsecase) DeleteChangeRequest(id int) error {
	err := u.ChangeRequestRepo.DeleteChangeRequest(id)
	if err != nil {
		return fmt.Errorf("failed to delete change request: %v", err)
	}

	return nil
}

func (u *ChangeRequestUsecase) ApproveChangeRequest(id int, approveMessage *string) (*dto.ChangeRequestResponse, error) {
	updatedChangeRequest, err := u.ChangeRequestRepo.ApproveChangeRequest(id, approveMessage)
	if err != nil {
		return nil, fmt.Errorf("failed to approve change request: %v", err)
	}

	response := &dto.ChangeRequestResponse{
		ID:                    updatedChangeRequest.ID,
		ChangeTitle:           updatedChangeRequest.ChangeTitle,
		Organization:          updatedChangeRequest.Organization,
		Product:               updatedChangeRequest.Product,
		ServiceID:             updatedChangeRequest.ServiceID,
		RequestorName:         updatedChangeRequest.RequestorName,
		RequestorContact:      updatedChangeRequest.RequestorContact,
		RequestorOrganization: updatedChangeRequest.RequestorOrganization,
		Description:           updatedChangeRequest.Description,
		Justification:         updatedChangeRequest.Justification,
		Attachment:            updatedChangeRequest.Attachment,
		RiskDescription:       updatedChangeRequest.RiskDescription,
		RiskLevel:             updatedChangeRequest.RiskLevel,
		ImpactDescription:     updatedChangeRequest.ImpactDescription,
		ImpactedServices:      updatedChangeRequest.ImpactedServices,
		Approvers:             updatedChangeRequest.Approvers,
		ApproveMessage:        updatedChangeRequest.ApproveMessage,
		CreatedAt:             updatedChangeRequest.CreatedAt,
		UpdatedAt:             updatedChangeRequest.UpdatedAt,
	}

	return response, nil
}

func (u *ChangeRequestUsecase) SearchChangeRequests(searchRequest dto.ChangeRequestSearchRequest) ([]dto.ChangeRequestResponse, error) {
	changeRequests, err := u.ChangeRequestRepo.SearchChangeRequests(
		searchRequest.ChangeTitle,
		searchRequest.Organization,
		searchRequest.Product,
		searchRequest.RiskLevel,
		searchRequest.RequestorName,
		searchRequest.ServiceID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to search change requests: %v", err)
	}

	var responses []dto.ChangeRequestResponse
	for _, changeRequest := range changeRequests {
		response := dto.ChangeRequestResponse{
			ID:                    changeRequest.ID,
			ChangeTitle:           changeRequest.ChangeTitle,
			Organization:          changeRequest.Organization,
			Product:               changeRequest.Product,
			ServiceID:             changeRequest.ServiceID,
			RequestorName:         changeRequest.RequestorName,
			RequestorContact:      changeRequest.RequestorContact,
			RequestorOrganization: changeRequest.RequestorOrganization,
			Description:           changeRequest.Description,
			Justification:         changeRequest.Justification,
			Attachment:            changeRequest.Attachment,
			RiskDescription:       changeRequest.RiskDescription,
			RiskLevel:             changeRequest.RiskLevel,
			ImpactDescription:     changeRequest.ImpactDescription,
			ImpactedServices:      changeRequest.ImpactedServices,
			Approvers:             changeRequest.Approvers,
			ApproveMessage:        changeRequest.ApproveMessage,
			CreatedAt:             changeRequest.CreatedAt,
			UpdatedAt:             changeRequest.UpdatedAt,
		}
		responses = append(responses, response)
	}

	return responses, nil
}
