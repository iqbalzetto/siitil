package repository

import "go-microservice-template/internal/domain/change-domain/entity"

type ChangeRequestRepo interface {
	GetAllChangeRequests() ([]entity.ChangeRequest, error)
	GetChangeRequestByID(id int) (*entity.ChangeRequest, error)
	GetChangeRequestsByServiceID(serviceID int) ([]entity.ChangeRequest, error)
	GetChangeRequestsByOrganization(organization string) ([]entity.ChangeRequest, error)
	GetChangeRequestsByRiskLevel(riskLevel string) ([]entity.ChangeRequest, error)
	CreateChangeRequest(changeRequest entity.ChangeRequest) (*entity.ChangeRequest, error)
	UpdateChangeRequest(id int, changeRequest entity.ChangeRequest) (*entity.ChangeRequest, error)
	DeleteChangeRequest(id int) error
	ApproveChangeRequest(id int, approveMessage *string) (*entity.ChangeRequest, error)
	SearchChangeRequests(changeTitle, organization, product, riskLevel, requestorName *string, serviceID *int) ([]entity.ChangeRequest, error)
}
