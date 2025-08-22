package entity

import "time"

type Service struct {
	ID               int        `json:"id" db:"id"`
	ServiceName      string     `json:"service_name" db:"service_name"`
	ServiceCode      string     `json:"service_code" db:"service_code"`
	Product          *string    `json:"product" db:"product"`
	Description      *string    `json:"description" db:"description"`
	Category         *string    `json:"category" db:"category"`
	SlaType          *string    `json:"sla_type" db:"sla_type"`
	ServiceOwner     *string    `json:"service_owner" db:"service_owner"`
	Status           *string    `json:"status" db:"status"`
	Dependencies     []string   `json:"dependencies" db:"dependencies"`
	RequestProcedure *string    `json:"request_procedure" db:"request_procedure"`
	Updates          *string    `json:"updates" db:"updates"`
	Organization     *string    `json:"organization" db:"organization"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt        *time.Time `json:"updated_at" db:"updated_at"`
}
