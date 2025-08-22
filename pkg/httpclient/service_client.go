package httpclient

import (
	"context"
	"fmt"
	"time"
)

// ServiceClient provides HTTP client functionality for service domain operations
type ServiceClient struct {
	client *DomainClient
}

// NewServiceClient creates a new service domain HTTP client
func NewServiceClient(baseURL string) *ServiceClient {
	return &ServiceClient{
		client: NewDomainClient(baseURL, 30*time.Second),
	}
}

// ServiceInfo represents basic service information for cross-domain communication
type ServiceInfo struct {
	ID          int      `json:"id"`
	ServiceName string   `json:"service_name"`
	ServiceCode string   `json:"service_code"`
	Product     *string  `json:"product"`
	Category    *string  `json:"category"`
	Status      *string  `json:"status"`
	ServiceOwner *string `json:"service_owner"`
	Organization *string `json:"organization"`
}

// ServiceValidationRequest represents a request to validate service existence
type ServiceValidationRequest struct {
	ServiceID int `json:"service_id"`
}

// ServiceValidationResponse represents the response from service validation
type ServiceValidationResponse struct {
	Valid   bool        `json:"valid"`
	Service ServiceInfo `json:"service,omitempty"`
}

// GetServiceByID retrieves service information by ID
func (c *ServiceClient) GetServiceByID(ctx context.Context, serviceID int) (*ServiceInfo, error) {
	endpoint := fmt.Sprintf("/v1/services/%d", serviceID)
	
	var service ServiceInfo
	if err := c.client.Get(ctx, endpoint, &service); err != nil {
		return nil, fmt.Errorf("failed to get service by ID %d: %w", serviceID, err)
	}
	
	return &service, nil
}

// ValidateService checks if a service exists and is active
func (c *ServiceClient) ValidateService(ctx context.Context, serviceID int) (*ServiceValidationResponse, error) {
	service, err := c.GetServiceByID(ctx, serviceID)
	if err != nil {
		return &ServiceValidationResponse{Valid: false}, nil
	}
	
	// Consider service valid if it exists and is active
	isActive := service.Status != nil && *service.Status == "Active"
	
	return &ServiceValidationResponse{
		Valid:   isActive,
		Service: *service,
	}, nil
}

// GetServicesByIDs retrieves multiple services by their IDs
func (c *ServiceClient) GetServicesByIDs(ctx context.Context, serviceIDs []int) ([]ServiceInfo, error) {
	// For simplicity, we'll make individual calls
	// In a real implementation, you might want a batch endpoint
	var services []ServiceInfo
	
	for _, serviceID := range serviceIDs {
		service, err := c.GetServiceByID(ctx, serviceID)
		if err != nil {
			// Log error but continue with other services
			continue
		}
		services = append(services, *service)
	}
	
	return services, nil
}

// ValidateServices checks if multiple services exist and are active
func (c *ServiceClient) ValidateServices(ctx context.Context, serviceIDs []int) (map[int]bool, error) {
	result := make(map[int]bool)
	
	for _, serviceID := range serviceIDs {
		validation, err := c.ValidateService(ctx, serviceID)
		if err != nil {
			result[serviceID] = false
			continue
		}
		result[serviceID] = validation.Valid
	}
	
	return result, nil
}

// GetServiceByCode retrieves service information by service code
func (c *ServiceClient) GetServiceByCode(ctx context.Context, serviceCode string) (*ServiceInfo, error) {
	endpoint := fmt.Sprintf("/v1/services/code/%s", serviceCode)
	
	var service ServiceInfo
	if err := c.client.Get(ctx, endpoint, &service); err != nil {
		return nil, fmt.Errorf("failed to get service by code %s: %w", serviceCode, err)
	}
	
	return &service, nil
}