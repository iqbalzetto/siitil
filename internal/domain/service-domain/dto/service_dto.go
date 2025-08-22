package dto

import "github.com/lib/pq"

type CreateServiceRequest struct {
	ServiceName      string         `json:"service_name" validate:"required"`
	ServiceCode      string         `json:"service_code" validate:"required"`
	Product          *string        `json:"product"`
	Description      *string        `json:"description"`
	Category         *string        `json:"category"`
	SlaType          *string        `json:"sla_type"`
	ServiceOwner     *string        `json:"service_owner"`
	Status           *string        `json:"status"`
	Dependencies     pq.StringArray `json:"dependencies"`
	RequestProcedure *string        `json:"request_procedure"`
	Updates          *string        `json:"updates"`
	Organization     *string        `json:"organization"`
}

type UpdateServiceRequest struct {
	ServiceName      *string        `json:"service_name"`
	ServiceCode      *string        `json:"service_code"`
	Product          *string        `json:"product"`
	Description      *string        `json:"description"`
	Category         *string        `json:"category"`
	SlaType          *string        `json:"sla_type"`
	ServiceOwner     *string        `json:"service_owner"`
	Status           *string        `json:"status"`
	Dependencies     pq.StringArray `json:"dependencies"`
	RequestProcedure *string        `json:"request_procedure"`
	Updates          *string        `json:"updates"`
	Organization     *string        `json:"organization"`
}

type ServiceResponse struct {
	ID               int      `json:"id"`
	ServiceName      string   `json:"service_name"`
	ServiceCode      string   `json:"service_code"`
	Product          *string  `json:"product"`
	Description      *string  `json:"description"`
	Category         *string  `json:"category"`
	SlaType          *string  `json:"sla_type"`
	ServiceOwner     *string  `json:"service_owner"`
	Status           *string  `json:"status"`
	Dependencies     []string `json:"dependencies"`
	RequestProcedure *string  `json:"request_procedure"`
	Updates          *string  `json:"updates"`
	Organization     *string  `json:"organization"`
	CreatedAt        string   `json:"created_at"`
	UpdatedAt        *string  `json:"updated_at"`
}

type ServiceSearchRequest struct {
	ServiceName  *string `json:"service_name"`
	ServiceCode  *string `json:"service_code"`
	Category     *string `json:"category"`
	Status       *string `json:"status"`
	Organization *string `json:"organization"`
}
