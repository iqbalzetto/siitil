package postgres

import (
	"database/sql"
	"fmt"
	"go-microservice-template/internal/domain/change-domain/entity"
	"strings"

	"github.com/lib/pq"
)

type ChangeRequestPostgresRepo struct {
	DB *sql.DB
}

func NewChangeRequestRepository(db *sql.DB) *ChangeRequestPostgresRepo {
	return &ChangeRequestPostgresRepo{DB: db}
}

func (r *ChangeRequestPostgresRepo) GetAllChangeRequests() ([]entity.ChangeRequest, error) {
	query := `
		SELECT id, change_title, organization, product, service_id, requestor_name, 
			   requestor_contact, requestor_organization, description, justification, 
			   attachment, risk_description, risk_level, impact_description, 
			   impacted_services, approvers, approve_message, created_at, updated_at 
		FROM change_requests 
		ORDER BY created_at DESC`

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %v", err)
	}
	defer rows.Close()

	var changeRequests []entity.ChangeRequest
	for rows.Next() {
		var changeRequest entity.ChangeRequest
		var impactedServices pq.Int64Array
		var approvers pq.StringArray

		err := rows.Scan(
			&changeRequest.ID,
			&changeRequest.ChangeTitle,
			&changeRequest.Organization,
			&changeRequest.Product,
			&changeRequest.ServiceID,
			&changeRequest.RequestorName,
			&changeRequest.RequestorContact,
			&changeRequest.RequestorOrganization,
			&changeRequest.Description,
			&changeRequest.Justification,
			&changeRequest.Attachment,
			&changeRequest.RiskDescription,
			&changeRequest.RiskLevel,
			&changeRequest.ImpactDescription,
			&impactedServices,
			&approvers,
			&changeRequest.ApproveMessage,
			&changeRequest.CreatedAt,
			&changeRequest.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		// Convert pq.Int64Array to []int
		changeRequest.ImpactedServices = make([]int, len(impactedServices))
		for i, v := range impactedServices {
			changeRequest.ImpactedServices[i] = int(v)
		}
		changeRequest.Approvers = []string(approvers)

		changeRequests = append(changeRequests, changeRequest)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %v", err)
	}

	return changeRequests, nil
}

func (r *ChangeRequestPostgresRepo) GetChangeRequestByID(id int) (*entity.ChangeRequest, error) {
	query := `
		SELECT id, change_title, organization, product, service_id, requestor_name, 
			   requestor_contact, requestor_organization, description, justification, 
			   attachment, risk_description, risk_level, impact_description, 
			   impacted_services, approvers, approve_message, created_at, updated_at 
		FROM change_requests 
		WHERE id = $1`

	var changeRequest entity.ChangeRequest
	var impactedServices pq.Int64Array
	var approvers pq.StringArray

	err := r.DB.QueryRow(query, id).Scan(
		&changeRequest.ID,
		&changeRequest.ChangeTitle,
		&changeRequest.Organization,
		&changeRequest.Product,
		&changeRequest.ServiceID,
		&changeRequest.RequestorName,
		&changeRequest.RequestorContact,
		&changeRequest.RequestorOrganization,
		&changeRequest.Description,
		&changeRequest.Justification,
		&changeRequest.Attachment,
		&changeRequest.RiskDescription,
		&changeRequest.RiskLevel,
		&changeRequest.ImpactDescription,
		&impactedServices,
		&approvers,
		&changeRequest.ApproveMessage,
		&changeRequest.CreatedAt,
		&changeRequest.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("change request not found")
		}
		return nil, fmt.Errorf("failed to get change request: %v", err)
	}

	// Convert pq.Int64Array to []int
	changeRequest.ImpactedServices = make([]int, len(impactedServices))
	for i, v := range impactedServices {
		changeRequest.ImpactedServices[i] = int(v)
	}
	changeRequest.Approvers = []string(approvers)

	return &changeRequest, nil
}

func (r *ChangeRequestPostgresRepo) GetChangeRequestsByServiceID(serviceID int) ([]entity.ChangeRequest, error) {
	query := `
		SELECT id, change_title, organization, product, service_id, requestor_name, 
			   requestor_contact, requestor_organization, description, justification, 
			   attachment, risk_description, risk_level, impact_description, 
			   impacted_services, approvers, approve_message, created_at, updated_at 
		FROM change_requests 
		WHERE service_id = $1 
		ORDER BY created_at DESC`

	rows, err := r.DB.Query(query, serviceID)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %v", err)
	}
	defer rows.Close()

	var changeRequests []entity.ChangeRequest
	for rows.Next() {
		var changeRequest entity.ChangeRequest
		var impactedServices pq.Int64Array
		var approvers pq.StringArray

		err := rows.Scan(
			&changeRequest.ID,
			&changeRequest.ChangeTitle,
			&changeRequest.Organization,
			&changeRequest.Product,
			&changeRequest.ServiceID,
			&changeRequest.RequestorName,
			&changeRequest.RequestorContact,
			&changeRequest.RequestorOrganization,
			&changeRequest.Description,
			&changeRequest.Justification,
			&changeRequest.Attachment,
			&changeRequest.RiskDescription,
			&changeRequest.RiskLevel,
			&changeRequest.ImpactDescription,
			&impactedServices,
			&approvers,
			&changeRequest.ApproveMessage,
			&changeRequest.CreatedAt,
			&changeRequest.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		// Convert pq.Int64Array to []int
		changeRequest.ImpactedServices = make([]int, len(impactedServices))
		for i, v := range impactedServices {
			changeRequest.ImpactedServices[i] = int(v)
		}
		changeRequest.Approvers = []string(approvers)

		changeRequests = append(changeRequests, changeRequest)
	}

	return changeRequests, nil
}

func (r *ChangeRequestPostgresRepo) GetChangeRequestsByOrganization(organization string) ([]entity.ChangeRequest, error) {
	query := `
		SELECT id, change_title, organization, product, service_id, requestor_name, 
			   requestor_contact, requestor_organization, description, justification, 
			   attachment, risk_description, risk_level, impact_description, 
			   impacted_services, approvers, approve_message, created_at, updated_at 
		FROM change_requests 
		WHERE organization = $1 
		ORDER BY created_at DESC`

	rows, err := r.DB.Query(query, organization)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %v", err)
	}
	defer rows.Close()

	var changeRequests []entity.ChangeRequest
	for rows.Next() {
		var changeRequest entity.ChangeRequest
		var impactedServices pq.Int64Array
		var approvers pq.StringArray

		err := rows.Scan(
			&changeRequest.ID,
			&changeRequest.ChangeTitle,
			&changeRequest.Organization,
			&changeRequest.Product,
			&changeRequest.ServiceID,
			&changeRequest.RequestorName,
			&changeRequest.RequestorContact,
			&changeRequest.RequestorOrganization,
			&changeRequest.Description,
			&changeRequest.Justification,
			&changeRequest.Attachment,
			&changeRequest.RiskDescription,
			&changeRequest.RiskLevel,
			&changeRequest.ImpactDescription,
			&impactedServices,
			&approvers,
			&changeRequest.ApproveMessage,
			&changeRequest.CreatedAt,
			&changeRequest.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		// Convert pq.Int64Array to []int
		changeRequest.ImpactedServices = make([]int, len(impactedServices))
		for i, v := range impactedServices {
			changeRequest.ImpactedServices[i] = int(v)
		}
		changeRequest.Approvers = []string(approvers)

		changeRequests = append(changeRequests, changeRequest)
	}

	return changeRequests, nil
}

func (r *ChangeRequestPostgresRepo) GetChangeRequestsByRiskLevel(riskLevel string) ([]entity.ChangeRequest, error) {
	query := `
		SELECT id, change_title, organization, product, service_id, requestor_name, 
			   requestor_contact, requestor_organization, description, justification, 
			   attachment, risk_description, risk_level, impact_description, 
			   impacted_services, approvers, approve_message, created_at, updated_at 
		FROM change_requests 
		WHERE risk_level = $1 
		ORDER BY created_at DESC`

	rows, err := r.DB.Query(query, riskLevel)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %v", err)
	}
	defer rows.Close()

	var changeRequests []entity.ChangeRequest
	for rows.Next() {
		var changeRequest entity.ChangeRequest
		var impactedServices pq.Int64Array
		var approvers pq.StringArray

		err := rows.Scan(
			&changeRequest.ID,
			&changeRequest.ChangeTitle,
			&changeRequest.Organization,
			&changeRequest.Product,
			&changeRequest.ServiceID,
			&changeRequest.RequestorName,
			&changeRequest.RequestorContact,
			&changeRequest.RequestorOrganization,
			&changeRequest.Description,
			&changeRequest.Justification,
			&changeRequest.Attachment,
			&changeRequest.RiskDescription,
			&changeRequest.RiskLevel,
			&changeRequest.ImpactDescription,
			&impactedServices,
			&approvers,
			&changeRequest.ApproveMessage,
			&changeRequest.CreatedAt,
			&changeRequest.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		// Convert pq.Int64Array to []int
		changeRequest.ImpactedServices = make([]int, len(impactedServices))
		for i, v := range impactedServices {
			changeRequest.ImpactedServices[i] = int(v)
		}
		changeRequest.Approvers = []string(approvers)

		changeRequests = append(changeRequests, changeRequest)
	}

	return changeRequests, nil
}

func (r *ChangeRequestPostgresRepo) CreateChangeRequest(changeRequest entity.ChangeRequest) (*entity.ChangeRequest, error) {
	query := `
		INSERT INTO change_requests (change_title, organization, product, service_id, 
									requestor_name, requestor_contact, requestor_organization, 
									description, justification, attachment, risk_description, 
									risk_level, impact_description, impacted_services, 
									approvers, approve_message) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16) 
		RETURNING id, change_title, organization, product, service_id, requestor_name, 
				  requestor_contact, requestor_organization, description, justification, 
				  attachment, risk_description, risk_level, impact_description, 
				  impacted_services, approvers, approve_message, created_at, updated_at`

	var createdChangeRequest entity.ChangeRequest
	var impactedServices pq.Int64Array
	var approvers pq.StringArray

	// Convert []int to pq.Int64Array
	impactedServicesInt64 := make([]int64, len(changeRequest.ImpactedServices))
	for i, v := range changeRequest.ImpactedServices {
		impactedServicesInt64[i] = int64(v)
	}

	err := r.DB.QueryRow(
		query,
		changeRequest.ChangeTitle,
		changeRequest.Organization,
		changeRequest.Product,
		changeRequest.ServiceID,
		changeRequest.RequestorName,
		changeRequest.RequestorContact,
		changeRequest.RequestorOrganization,
		changeRequest.Description,
		changeRequest.Justification,
		changeRequest.Attachment,
		changeRequest.RiskDescription,
		changeRequest.RiskLevel,
		changeRequest.ImpactDescription,
		pq.Array(impactedServicesInt64),
		pq.Array(changeRequest.Approvers),
		changeRequest.ApproveMessage,
	).Scan(
		&createdChangeRequest.ID,
		&createdChangeRequest.ChangeTitle,
		&createdChangeRequest.Organization,
		&createdChangeRequest.Product,
		&createdChangeRequest.ServiceID,
		&createdChangeRequest.RequestorName,
		&createdChangeRequest.RequestorContact,
		&createdChangeRequest.RequestorOrganization,
		&createdChangeRequest.Description,
		&createdChangeRequest.Justification,
		&createdChangeRequest.Attachment,
		&createdChangeRequest.RiskDescription,
		&createdChangeRequest.RiskLevel,
		&createdChangeRequest.ImpactDescription,
		&impactedServices,
		&approvers,
		&createdChangeRequest.ApproveMessage,
		&createdChangeRequest.CreatedAt,
		&createdChangeRequest.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create change request: %v", err)
	}

	// Convert pq.Int64Array to []int
	createdChangeRequest.ImpactedServices = make([]int, len(impactedServices))
	for i, v := range impactedServices {
		createdChangeRequest.ImpactedServices[i] = int(v)
	}
	createdChangeRequest.Approvers = []string(approvers)

	return &createdChangeRequest, nil
}

func (r *ChangeRequestPostgresRepo) UpdateChangeRequest(id int, changeRequest entity.ChangeRequest) (*entity.ChangeRequest, error) {
	query := `
		UPDATE change_requests 
		SET change_title = $1, organization = $2, product = $3, service_id = $4, 
			requestor_name = $5, requestor_contact = $6, requestor_organization = $7, 
			description = $8, justification = $9, attachment = $10, 
			risk_description = $11, risk_level = $12, impact_description = $13, 
			impacted_services = $14, approvers = $15, approve_message = $16, 
			updated_at = NOW() 
		WHERE id = $17 
		RETURNING id, change_title, organization, product, service_id, requestor_name, 
				  requestor_contact, requestor_organization, description, justification, 
				  attachment, risk_description, risk_level, impact_description, 
				  impacted_services, approvers, approve_message, created_at, updated_at`

	var updatedChangeRequest entity.ChangeRequest
	var impactedServices pq.Int64Array
	var approvers pq.StringArray

	// Convert []int to pq.Int64Array
	impactedServicesInt64 := make([]int64, len(changeRequest.ImpactedServices))
	for i, v := range changeRequest.ImpactedServices {
		impactedServicesInt64[i] = int64(v)
	}

	err := r.DB.QueryRow(
		query,
		changeRequest.ChangeTitle,
		changeRequest.Organization,
		changeRequest.Product,
		changeRequest.ServiceID,
		changeRequest.RequestorName,
		changeRequest.RequestorContact,
		changeRequest.RequestorOrganization,
		changeRequest.Description,
		changeRequest.Justification,
		changeRequest.Attachment,
		changeRequest.RiskDescription,
		changeRequest.RiskLevel,
		changeRequest.ImpactDescription,
		pq.Array(impactedServicesInt64),
		pq.Array(changeRequest.Approvers),
		changeRequest.ApproveMessage,
		id,
	).Scan(
		&updatedChangeRequest.ID,
		&updatedChangeRequest.ChangeTitle,
		&updatedChangeRequest.Organization,
		&updatedChangeRequest.Product,
		&updatedChangeRequest.ServiceID,
		&updatedChangeRequest.RequestorName,
		&updatedChangeRequest.RequestorContact,
		&updatedChangeRequest.RequestorOrganization,
		&updatedChangeRequest.Description,
		&updatedChangeRequest.Justification,
		&updatedChangeRequest.Attachment,
		&updatedChangeRequest.RiskDescription,
		&updatedChangeRequest.RiskLevel,
		&updatedChangeRequest.ImpactDescription,
		&impactedServices,
		&approvers,
		&updatedChangeRequest.ApproveMessage,
		&updatedChangeRequest.CreatedAt,
		&updatedChangeRequest.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("change request not found")
		}
		return nil, fmt.Errorf("failed to update change request: %v", err)
	}

	// Convert pq.Int64Array to []int
	updatedChangeRequest.ImpactedServices = make([]int, len(impactedServices))
	for i, v := range impactedServices {
		updatedChangeRequest.ImpactedServices[i] = int(v)
	}
	updatedChangeRequest.Approvers = []string(approvers)

	return &updatedChangeRequest, nil
}

func (r *ChangeRequestPostgresRepo) DeleteChangeRequest(id int) error {
	query := `DELETE FROM change_requests WHERE id = $1`

	result, err := r.DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete change request: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("change request not found")
	}

	return nil
}

func (r *ChangeRequestPostgresRepo) ApproveChangeRequest(id int, approveMessage *string) (*entity.ChangeRequest, error) {
	query := `
		UPDATE change_requests 
		SET approve_message = $1, updated_at = NOW() 
		WHERE id = $2 
		RETURNING id, change_title, organization, product, service_id, requestor_name, 
				  requestor_contact, requestor_organization, description, justification, 
				  attachment, risk_description, risk_level, impact_description, 
				  impacted_services, approvers, approve_message, created_at, updated_at`

	var changeRequest entity.ChangeRequest
	var impactedServices pq.Int64Array
	var approvers pq.StringArray

	err := r.DB.QueryRow(query, approveMessage, id).Scan(
		&changeRequest.ID,
		&changeRequest.ChangeTitle,
		&changeRequest.Organization,
		&changeRequest.Product,
		&changeRequest.ServiceID,
		&changeRequest.RequestorName,
		&changeRequest.RequestorContact,
		&changeRequest.RequestorOrganization,
		&changeRequest.Description,
		&changeRequest.Justification,
		&changeRequest.Attachment,
		&changeRequest.RiskDescription,
		&changeRequest.RiskLevel,
		&changeRequest.ImpactDescription,
		&impactedServices,
		&approvers,
		&changeRequest.ApproveMessage,
		&changeRequest.CreatedAt,
		&changeRequest.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("change request not found")
		}
		return nil, fmt.Errorf("failed to approve change request: %v", err)
	}

	// Convert pq.Int64Array to []int
	changeRequest.ImpactedServices = make([]int, len(impactedServices))
	for i, v := range impactedServices {
		changeRequest.ImpactedServices[i] = int(v)
	}
	changeRequest.Approvers = []string(approvers)

	return &changeRequest, nil
}

func (r *ChangeRequestPostgresRepo) SearchChangeRequests(changeTitle, organization, product, riskLevel, requestorName *string, serviceID *int) ([]entity.ChangeRequest, error) {
	baseQuery := `
		SELECT id, change_title, organization, product, service_id, requestor_name, 
			   requestor_contact, requestor_organization, description, justification, 
			   attachment, risk_description, risk_level, impact_description, 
			   impacted_services, approvers, approve_message, created_at, updated_at 
		FROM change_requests WHERE 1=1`

	var conditions []string
	var args []interface{}
	argIndex := 1

	if changeTitle != nil && *changeTitle != "" {
		conditions = append(conditions, fmt.Sprintf(" AND change_title ILIKE $%d", argIndex))
		args = append(args, "%"+*changeTitle+"%")
		argIndex++
	}

	if organization != nil && *organization != "" {
		conditions = append(conditions, fmt.Sprintf(" AND organization = $%d", argIndex))
		args = append(args, *organization)
		argIndex++
	}

	if product != nil && *product != "" {
		conditions = append(conditions, fmt.Sprintf(" AND product = $%d", argIndex))
		args = append(args, *product)
		argIndex++
	}

	if riskLevel != nil && *riskLevel != "" {
		conditions = append(conditions, fmt.Sprintf(" AND risk_level = $%d", argIndex))
		args = append(args, *riskLevel)
		argIndex++
	}

	if requestorName != nil && *requestorName != "" {
		conditions = append(conditions, fmt.Sprintf(" AND requestor_name ILIKE $%d", argIndex))
		args = append(args, "%"+*requestorName+"%")
		argIndex++
	}

	if serviceID != nil {
		conditions = append(conditions, fmt.Sprintf(" AND service_id = $%d", argIndex))
		args = append(args, *serviceID)
		argIndex++
	}

	query := baseQuery + strings.Join(conditions, "") + " ORDER BY created_at DESC"

	rows, err := r.DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute search query: %v", err)
	}
	defer rows.Close()

	var changeRequests []entity.ChangeRequest
	for rows.Next() {
		var changeRequest entity.ChangeRequest
		var impactedServices pq.Int64Array
		var approvers pq.StringArray

		err := rows.Scan(
			&changeRequest.ID,
			&changeRequest.ChangeTitle,
			&changeRequest.Organization,
			&changeRequest.Product,
			&changeRequest.ServiceID,
			&changeRequest.RequestorName,
			&changeRequest.RequestorContact,
			&changeRequest.RequestorOrganization,
			&changeRequest.Description,
			&changeRequest.Justification,
			&changeRequest.Attachment,
			&changeRequest.RiskDescription,
			&changeRequest.RiskLevel,
			&changeRequest.ImpactDescription,
			&impactedServices,
			&approvers,
			&changeRequest.ApproveMessage,
			&changeRequest.CreatedAt,
			&changeRequest.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		// Convert pq.Int64Array to []int
		changeRequest.ImpactedServices = make([]int, len(impactedServices))
		for i, v := range impactedServices {
			changeRequest.ImpactedServices[i] = int(v)
		}
		changeRequest.Approvers = []string(approvers)

		changeRequests = append(changeRequests, changeRequest)
	}

	return changeRequests, nil
}
