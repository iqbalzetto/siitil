package usecase

import (
	"bytes"
	"context"
	"fmt"
	"go-microservice-template/internal/domain/service-domain/dto"
	"go-microservice-template/internal/domain/service-domain/entity"
	"go-microservice-template/internal/domain/service-domain/repository"

	"github.com/xuri/excelize/v2"
)

type ServiceUsecase struct {
	serviceRepo repository.ServiceRepo
}

func NewServiceUsecase(
	serviceRepo repository.ServiceRepo,
) *ServiceUsecase {
	return &ServiceUsecase{
		serviceRepo: serviceRepo,
	}
}

func (u *ServiceUsecase) GetAllServices(ctx context.Context) ([]entity.Service, error) {
	return u.serviceRepo.GetAllServices()
}

func (u *ServiceUsecase) GetServiceByID(ctx context.Context, id int) (*entity.Service, error) {
	return u.serviceRepo.GetServiceByID(id)
}

func (u *ServiceUsecase) GetServiceByCode(ctx context.Context, serviceCode string) (*entity.Service, error) {
	return u.serviceRepo.GetServiceByCode(serviceCode)
}

func (u *ServiceUsecase) GetServicesByCategory(ctx context.Context, category string) ([]entity.Service, error) {
	return u.serviceRepo.GetServicesByCategory(category)
}

func (u *ServiceUsecase) GetServicesByOrganization(ctx context.Context, organization string) ([]entity.Service, error) {
	return u.serviceRepo.GetServicesByOrganization(organization)
}

func (u *ServiceUsecase) CreateService(ctx context.Context, req dto.CreateServiceRequest) (*entity.Service, error) {
	// Set default status if not provided
	status := req.Status
	if status == nil {
		defaultStatus := "active"
		status = &defaultStatus
	}

	// Convert dependencies from pq.StringArray to []string
	dependencies := []string(req.Dependencies)

	service := entity.Service{
		ServiceName:      req.ServiceName,
		ServiceCode:      req.ServiceCode,
		Product:          req.Product,
		Description:      req.Description,
		Category:         req.Category,
		SlaType:          req.SlaType,
		ServiceOwner:     req.ServiceOwner,
		Status:           status,
		Dependencies:     dependencies,
		RequestProcedure: req.RequestProcedure,
		Updates:          req.Updates,
		Organization:     req.Organization,
	}

	return u.serviceRepo.CreateService(service)
}

func (u *ServiceUsecase) UpdateService(ctx context.Context, id int, req dto.UpdateServiceRequest) (*entity.Service, error) {
	// Get existing service
	existingService, err := u.serviceRepo.GetServiceByID(id)
	if err != nil {
		return nil, fmt.Errorf("service not found: %v", err)
	}

	// Update fields if provided
	if req.ServiceName != nil {
		existingService.ServiceName = *req.ServiceName
	}
	if req.ServiceCode != nil {
		existingService.ServiceCode = *req.ServiceCode
	}
	if req.Product != nil {
		existingService.Product = req.Product
	}
	if req.Description != nil {
		existingService.Description = req.Description
	}
	if req.Category != nil {
		existingService.Category = req.Category
	}
	if req.SlaType != nil {
		existingService.SlaType = req.SlaType
	}
	if req.ServiceOwner != nil {
		existingService.ServiceOwner = req.ServiceOwner
	}
	if req.Status != nil {
		existingService.Status = req.Status
	}
	if req.Dependencies != nil {
		existingService.Dependencies = []string(req.Dependencies)
	}
	if req.RequestProcedure != nil {
		existingService.RequestProcedure = req.RequestProcedure
	}
	if req.Updates != nil {
		existingService.Updates = req.Updates
	}
	if req.Organization != nil {
		existingService.Organization = req.Organization
	}

	return u.serviceRepo.UpdateService(id, *existingService)
}

func (u *ServiceUsecase) DeleteService(ctx context.Context, id int) error {
	return u.serviceRepo.DeleteService(id)
}

func (u *ServiceUsecase) SearchServices(ctx context.Context, req dto.ServiceSearchRequest) ([]entity.Service, error) {
	return u.serviceRepo.SearchServices(req.ServiceName, req.Category, req.Status, req.Organization)
}

func (u *ServiceUsecase) ExportToExcel(ctx context.Context) (*bytes.Buffer, error) {
	// Get all services
	services, err := u.serviceRepo.GetAllServices()
	if err != nil {
		return nil, fmt.Errorf("failed to get services: %v", err)
	}
	if len(services) == 0 {
		return nil, fmt.Errorf("no services found")
	}

	// Create a new Excel file
	f := excelize.NewFile()

	// Create a new sheet
	sheetName := "Services"
	f.SetSheetName("Sheet1", sheetName)

	// Set the headers
	headers := []string{"ID", "Service Name", "Service Code", "Product", "Description",
		"Category", "SLA Type", "Service Owner", "Status", "Dependencies",
		"Request Procedure", "Updates", "Organization", "Created At"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, header)
	}

	// Set the data
	for i, service := range services {
		row := i + 2

		cellID, _ := excelize.CoordinatesToCellName(1, row)
		cellServiceName, _ := excelize.CoordinatesToCellName(2, row)
		cellServiceCode, _ := excelize.CoordinatesToCellName(3, row)
		cellProduct, _ := excelize.CoordinatesToCellName(4, row)
		cellDescription, _ := excelize.CoordinatesToCellName(5, row)
		cellCategory, _ := excelize.CoordinatesToCellName(6, row)
		cellSlaType, _ := excelize.CoordinatesToCellName(7, row)
		cellServiceOwner, _ := excelize.CoordinatesToCellName(8, row)
		cellStatus, _ := excelize.CoordinatesToCellName(9, row)
		cellDependencies, _ := excelize.CoordinatesToCellName(10, row)
		cellRequestProcedure, _ := excelize.CoordinatesToCellName(11, row)
		cellUpdates, _ := excelize.CoordinatesToCellName(12, row)
		cellOrganization, _ := excelize.CoordinatesToCellName(13, row)
		cellCreatedAt, _ := excelize.CoordinatesToCellName(14, row)

		f.SetCellValue(sheetName, cellID, service.ID)
		f.SetCellValue(sheetName, cellServiceName, service.ServiceName)
		f.SetCellValue(sheetName, cellServiceCode, service.ServiceCode)

		product := ""
		if service.Product != nil {
			product = *service.Product
		}
		f.SetCellValue(sheetName, cellProduct, product)

		description := ""
		if service.Description != nil {
			description = *service.Description
		}
		f.SetCellValue(sheetName, cellDescription, description)

		category := ""
		if service.Category != nil {
			category = *service.Category
		}
		f.SetCellValue(sheetName, cellCategory, category)

		slaType := ""
		if service.SlaType != nil {
			slaType = *service.SlaType
		}
		f.SetCellValue(sheetName, cellSlaType, slaType)

		serviceOwner := ""
		if service.ServiceOwner != nil {
			serviceOwner = *service.ServiceOwner
		}
		f.SetCellValue(sheetName, cellServiceOwner, serviceOwner)

		status := ""
		if service.Status != nil {
			status = *service.Status
		}
		f.SetCellValue(sheetName, cellStatus, status)

		// Join dependencies with comma
		dependencies := ""
		if len(service.Dependencies) > 0 {
			dependencies = fmt.Sprintf("%v", service.Dependencies)
		}
		f.SetCellValue(sheetName, cellDependencies, dependencies)

		requestProcedure := ""
		if service.RequestProcedure != nil {
			requestProcedure = *service.RequestProcedure
		}
		f.SetCellValue(sheetName, cellRequestProcedure, requestProcedure)

		updates := ""
		if service.Updates != nil {
			updates = *service.Updates
		}
		f.SetCellValue(sheetName, cellUpdates, updates)

		organization := ""
		if service.Organization != nil {
			organization = *service.Organization
		}
		f.SetCellValue(sheetName, cellOrganization, organization)

		f.SetCellValue(sheetName, cellCreatedAt, service.CreatedAt.Format("2006-01-02 15:04:05"))
	}

	// Save to buffer
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, fmt.Errorf("failed to write excel file: %v", err)
	}

	return &buf, nil
}
