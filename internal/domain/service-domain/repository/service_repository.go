package repository

import "go-microservice-template/internal/domain/service-domain/entity"

type ServiceRepo interface {
	GetAllServices() ([]entity.Service, error)
	GetServiceByID(id int) (*entity.Service, error)
	GetServiceByCode(serviceCode string) (*entity.Service, error)
	GetServicesByCategory(category string) ([]entity.Service, error)
	GetServicesByOrganization(organization string) ([]entity.Service, error)
	CreateService(service entity.Service) (*entity.Service, error)
	UpdateService(id int, service entity.Service) (*entity.Service, error)
	DeleteService(id int) error
	SearchServices(serviceName, category, status, organization *string) ([]entity.Service, error)
}
