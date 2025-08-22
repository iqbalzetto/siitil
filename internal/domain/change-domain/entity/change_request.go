package entity

import "time"

type ChangeRequest struct {
	ID                    int        `json:"id" db:"id"`
	ChangeTitle           string     `json:"change_title" db:"change_title"`
	Organization          *string    `json:"organization" db:"organization"`
	Product               *string    `json:"product" db:"product"`
	ServiceID             *int       `json:"service_id" db:"service_id"`
	RequestorName         *string    `json:"requestor_name" db:"requestor_name"`
	RequestorContact      *string    `json:"requestor_contact" db:"requestor_contact"`
	RequestorOrganization *string    `json:"requestor_organization" db:"requestor_organization"`
	Description           *string    `json:"description" db:"description"`
	Justification         *string    `json:"justification" db:"justification"`
	Attachment            *string    `json:"attachment" db:"attachment"`
	RiskDescription       *string    `json:"risk_description" db:"risk_description"`
	RiskLevel             *string    `json:"risk_level" db:"risk_level"`
	ImpactDescription     *string    `json:"impact_description" db:"impact_description"`
	ImpactedServices      []int      `json:"impacted_services" db:"impacted_services"`
	Approvers             []string   `json:"approvers" db:"approvers"`
	ApproveMessage        *string    `json:"approve_message" db:"approve_message"`
	CreatedAt             time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt             *time.Time `json:"updated_at" db:"updated_at"`
}
