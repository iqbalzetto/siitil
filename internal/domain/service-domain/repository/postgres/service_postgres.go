package postgres

import (
	"database/sql"
	"fmt"
	"go-microservice-template/internal/domain/service-domain/entity"
	"strings"

	"github.com/lib/pq"
)

type ServicePostgresRepo struct {
	DB *sql.DB
}

func NewServiceRepository(db *sql.DB) *ServicePostgresRepo {
	return &ServicePostgresRepo{DB: db}
}

func (r *ServicePostgresRepo) GetAllServices() ([]entity.Service, error) {
	query := `
		SELECT id, service_name, service_code, product, description, category, 
			   sla_type, service_owner, status, dependencies, request_procedure, 
			   updates, organization, created_at, updated_at 
		FROM services 
		ORDER BY created_at DESC`

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %v", err)
	}
	defer rows.Close()

	var services []entity.Service
	for rows.Next() {
		var service entity.Service
		var dependencies pq.StringArray

		err := rows.Scan(
			&service.ID,
			&service.ServiceName,
			&service.ServiceCode,
			&service.Product,
			&service.Description,
			&service.Category,
			&service.SlaType,
			&service.ServiceOwner,
			&service.Status,
			&dependencies,
			&service.RequestProcedure,
			&service.Updates,
			&service.Organization,
			&service.CreatedAt,
			&service.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		service.Dependencies = []string(dependencies)
		services = append(services, service)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %v", err)
	}

	return services, nil
}

func (r *ServicePostgresRepo) GetServiceByID(id int) (*entity.Service, error) {
	query := `
		SELECT id, service_name, service_code, product, description, category, 
			   sla_type, service_owner, status, dependencies, request_procedure, 
			   updates, organization, created_at, updated_at 
		FROM services 
		WHERE id = $1`

	var service entity.Service
	var dependencies pq.StringArray

	err := r.DB.QueryRow(query, id).Scan(
		&service.ID,
		&service.ServiceName,
		&service.ServiceCode,
		&service.Product,
		&service.Description,
		&service.Category,
		&service.SlaType,
		&service.ServiceOwner,
		&service.Status,
		&dependencies,
		&service.RequestProcedure,
		&service.Updates,
		&service.Organization,
		&service.CreatedAt,
		&service.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("service not found")
		}
		return nil, fmt.Errorf("failed to get service: %v", err)
	}

	service.Dependencies = []string(dependencies)
	return &service, nil
}

func (r *ServicePostgresRepo) GetServiceByCode(serviceCode string) (*entity.Service, error) {
	query := `
		SELECT id, service_name, service_code, product, description, category, 
			   sla_type, service_owner, status, dependencies, request_procedure, 
			   updates, organization, created_at, updated_at 
		FROM services 
		WHERE service_code = $1`

	var service entity.Service
	var dependencies pq.StringArray

	err := r.DB.QueryRow(query, serviceCode).Scan(
		&service.ID,
		&service.ServiceName,
		&service.ServiceCode,
		&service.Product,
		&service.Description,
		&service.Category,
		&service.SlaType,
		&service.ServiceOwner,
		&service.Status,
		&dependencies,
		&service.RequestProcedure,
		&service.Updates,
		&service.Organization,
		&service.CreatedAt,
		&service.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("service not found")
		}
		return nil, fmt.Errorf("failed to get service: %v", err)
	}

	service.Dependencies = []string(dependencies)
	return &service, nil
}

func (r *ServicePostgresRepo) GetServicesByCategory(category string) ([]entity.Service, error) {
	query := `
		SELECT id, service_name, service_code, product, description, category, 
			   sla_type, service_owner, status, dependencies, request_procedure, 
			   updates, organization, created_at, updated_at 
		FROM services 
		WHERE category = $1 
		ORDER BY created_at DESC`

	rows, err := r.DB.Query(query, category)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %v", err)
	}
	defer rows.Close()

	var services []entity.Service
	for rows.Next() {
		var service entity.Service
		var dependencies pq.StringArray

		err := rows.Scan(
			&service.ID,
			&service.ServiceName,
			&service.ServiceCode,
			&service.Product,
			&service.Description,
			&service.Category,
			&service.SlaType,
			&service.ServiceOwner,
			&service.Status,
			&dependencies,
			&service.RequestProcedure,
			&service.Updates,
			&service.Organization,
			&service.CreatedAt,
			&service.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		service.Dependencies = []string(dependencies)
		services = append(services, service)
	}

	return services, nil
}

func (r *ServicePostgresRepo) GetServicesByOrganization(organization string) ([]entity.Service, error) {
	query := `
		SELECT id, service_name, service_code, product, description, category, 
			   sla_type, service_owner, status, dependencies, request_procedure, 
			   updates, organization, created_at, updated_at 
		FROM services 
		WHERE organization = $1 
		ORDER BY created_at DESC`

	rows, err := r.DB.Query(query, organization)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %v", err)
	}
	defer rows.Close()

	var services []entity.Service
	for rows.Next() {
		var service entity.Service
		var dependencies pq.StringArray

		err := rows.Scan(
			&service.ID,
			&service.ServiceName,
			&service.ServiceCode,
			&service.Product,
			&service.Description,
			&service.Category,
			&service.SlaType,
			&service.ServiceOwner,
			&service.Status,
			&dependencies,
			&service.RequestProcedure,
			&service.Updates,
			&service.Organization,
			&service.CreatedAt,
			&service.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		service.Dependencies = []string(dependencies)
		services = append(services, service)
	}

	return services, nil
}

func (r *ServicePostgresRepo) CreateService(service entity.Service) (*entity.Service, error) {
	query := `
		INSERT INTO services (service_name, service_code, product, description, category, 
							 sla_type, service_owner, status, dependencies, request_procedure, 
							 updates, organization) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) 
		RETURNING id, service_name, service_code, product, description, category, 
				  sla_type, service_owner, status, dependencies, request_procedure, 
				  updates, organization, created_at, updated_at`

	var createdService entity.Service
	var dependencies pq.StringArray

	err := r.DB.QueryRow(
		query,
		service.ServiceName,
		service.ServiceCode,
		service.Product,
		service.Description,
		service.Category,
		service.SlaType,
		service.ServiceOwner,
		service.Status,
		pq.Array(service.Dependencies),
		service.RequestProcedure,
		service.Updates,
		service.Organization,
	).Scan(
		&createdService.ID,
		&createdService.ServiceName,
		&createdService.ServiceCode,
		&createdService.Product,
		&createdService.Description,
		&createdService.Category,
		&createdService.SlaType,
		&createdService.ServiceOwner,
		&createdService.Status,
		&dependencies,
		&createdService.RequestProcedure,
		&createdService.Updates,
		&createdService.Organization,
		&createdService.CreatedAt,
		&createdService.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create service: %v", err)
	}

	createdService.Dependencies = []string(dependencies)
	return &createdService, nil
}

func (r *ServicePostgresRepo) UpdateService(id int, service entity.Service) (*entity.Service, error) {
	query := `
		UPDATE services 
		SET service_name = $1, service_code = $2, product = $3, description = $4, 
			category = $5, sla_type = $6, service_owner = $7, status = $8, 
			dependencies = $9, request_procedure = $10, updates = $11, 
			organization = $12, updated_at = NOW() 
		WHERE id = $13 
		RETURNING id, service_name, service_code, product, description, category, 
				  sla_type, service_owner, status, dependencies, request_procedure, 
				  updates, organization, created_at, updated_at`

	var updatedService entity.Service
	var dependencies pq.StringArray

	err := r.DB.QueryRow(
		query,
		service.ServiceName,
		service.ServiceCode,
		service.Product,
		service.Description,
		service.Category,
		service.SlaType,
		service.ServiceOwner,
		service.Status,
		pq.Array(service.Dependencies),
		service.RequestProcedure,
		service.Updates,
		service.Organization,
		id,
	).Scan(
		&updatedService.ID,
		&updatedService.ServiceName,
		&updatedService.ServiceCode,
		&updatedService.Product,
		&updatedService.Description,
		&updatedService.Category,
		&updatedService.SlaType,
		&updatedService.ServiceOwner,
		&updatedService.Status,
		&dependencies,
		&updatedService.RequestProcedure,
		&updatedService.Updates,
		&updatedService.Organization,
		&updatedService.CreatedAt,
		&updatedService.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("service not found")
		}
		return nil, fmt.Errorf("failed to update service: %v", err)
	}

	updatedService.Dependencies = []string(dependencies)
	return &updatedService, nil
}

func (r *ServicePostgresRepo) DeleteService(id int) error {
	query := `DELETE FROM services WHERE id = $1`

	result, err := r.DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete service: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("service not found")
	}

	return nil
}

func (r *ServicePostgresRepo) SearchServices(serviceName, category, status, organization *string) ([]entity.Service, error) {
	baseQuery := `
		SELECT id, service_name, service_code, product, description, category, 
			   sla_type, service_owner, status, dependencies, request_procedure, 
			   updates, organization, created_at, updated_at 
		FROM services WHERE 1=1`

	var conditions []string
	var args []interface{}
	argIndex := 1

	if serviceName != nil && *serviceName != "" {
		conditions = append(conditions, fmt.Sprintf(" AND service_name ILIKE $%d", argIndex))
		args = append(args, "%"+*serviceName+"%")
		argIndex++
	}

	if category != nil && *category != "" {
		conditions = append(conditions, fmt.Sprintf(" AND category = $%d", argIndex))
		args = append(args, *category)
		argIndex++
	}

	if status != nil && *status != "" {
		conditions = append(conditions, fmt.Sprintf(" AND status = $%d", argIndex))
		args = append(args, *status)
		argIndex++
	}

	if organization != nil && *organization != "" {
		conditions = append(conditions, fmt.Sprintf(" AND organization = $%d", argIndex))
		args = append(args, *organization)
		argIndex++
	}

	query := baseQuery + strings.Join(conditions, "") + " ORDER BY created_at DESC"

	rows, err := r.DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute search query: %v", err)
	}
	defer rows.Close()

	var services []entity.Service
	for rows.Next() {
		var service entity.Service
		var dependencies pq.StringArray

		err := rows.Scan(
			&service.ID,
			&service.ServiceName,
			&service.ServiceCode,
			&service.Product,
			&service.Description,
			&service.Category,
			&service.SlaType,
			&service.ServiceOwner,
			&service.Status,
			&dependencies,
			&service.RequestProcedure,
			&service.Updates,
			&service.Organization,
			&service.CreatedAt,
			&service.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		service.Dependencies = []string(dependencies)
		services = append(services, service)
	}

	return services, nil
}
