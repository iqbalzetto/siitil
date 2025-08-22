package dto

import (
	"go-microservice-template/internal/domain/change-domain/entity"
	"go-microservice-template/pkg/httpclient"
)

// ChangeRequestWithDetailsResponse represents a change request with enriched details from other domains
type ChangeRequestWithDetailsResponse struct {
	entity.ChangeRequest
	ServiceDetails           *httpclient.ServiceInfo `json:"service_details,omitempty"`
	ImpactedServicesDetails  []httpclient.ServiceInfo `json:"impacted_services_details,omitempty"`
	ApproverDetails          []httpclient.UserInfo    `json:"approver_details,omitempty"`
}

// Extended DTOs for change requests with additional functionality