package dto

import (
	"time"
)

type CreateChangeRequestRequest struct {
	ChangeTitle           string   `json:"change_title" validate:"required"`
	Organization          *string  `json:"organization"`
	Product               *string  `json:"product"`
	ServiceID             *int     `json:"service_id"`
	RequestorName         *string  `json:"requestor_name"`
	RequestorContact      *string  `json:"requestor_contact"`
	RequestorOrganization *string  `json:"requestor_organization"`
	Description           *string  `json:"description"`
	Justification         *string  `json:"justification"`
	Attachment            *string  `json:"attachment"`
	RiskDescription       *string  `json:"risk_description"`
	RiskLevel             *string  `json:"risk_level"`
	ImpactDescription     *string  `json:"impact_description"`
	ImpactedServices      []int    `json:"impacted_services"`
	Approvers             []string `json:"approvers"`
	ApproveMessage        *string  `json:"approve_message"`
}

type UpdateChangeRequestRequest struct {
	ChangeTitle           *string  `json:"change_title"`
	Organization          *string  `json:"organization"`
	Product               *string  `json:"product"`
	ServiceID             *int     `json:"service_id"`
	RequestorName         *string  `json:"requestor_name"`
	RequestorContact      *string  `json:"requestor_contact"`
	RequestorOrganization *string  `json:"requestor_organization"`
	Description           *string  `json:"description"`
	Justification         *string  `json:"justification"`
	Attachment            *string  `json:"attachment"`
	RiskDescription       *string  `json:"risk_description"`
	RiskLevel             *string  `json:"risk_level"`
	ImpactDescription     *string  `json:"impact_description"`
	ImpactedServices      []int    `json:"impacted_services"`
	Approvers             []string `json:"approvers"`
	ApproveMessage        *string  `json:"approve_message"`
}

type ChangeRequestResponse struct {
	ID                    int        `json:"id"`
	ChangeTitle           string     `json:"change_title"`
	Organization          *string    `json:"organization"`
	Product               *string    `json:"product"`
	ServiceID             *int       `json:"service_id"`
	RequestorName         *string    `json:"requestor_name"`
	RequestorContact      *string    `json:"requestor_contact"`
	RequestorOrganization *string    `json:"requestor_organization"`
	Description           *string    `json:"description"`
	Justification         *string    `json:"justification"`
	Attachment            *string    `json:"attachment"`
	RiskDescription       *string    `json:"risk_description"`
	RiskLevel             *string    `json:"risk_level"`
	ImpactDescription     *string    `json:"impact_description"`
	ImpactedServices      []int      `json:"impacted_services"`
	Approvers             []string   `json:"approvers"`
	ApproveMessage        *string    `json:"approve_message"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             *time.Time `json:"updated_at"`
}

type ChangeRequestSearchRequest struct {
	ChangeTitle   *string `json:"change_title"`
	Organization  *string `json:"organization"`
	Product       *string `json:"product"`
	ServiceID     *int    `json:"service_id"`
	RiskLevel     *string `json:"risk_level"`
	RequestorName *string `json:"requestor_name"`
}

type ApproveChangeRequestRequest struct {
	ApproveMessage *string `json:"approve_message"`
}
