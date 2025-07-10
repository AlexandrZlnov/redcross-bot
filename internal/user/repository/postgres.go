package repository

import (
	"database/sql"
	"fmt"
	"rrc-bot/internal/config"
	"rrc-bot/internal/logger"
	"rrc-bot/internal/user/domain"

	"github.com/lib/pq"
)

type EmployeeRepositoryPostgres struct {
	db *sql.DB
}

func NewEmployeeRepositoryPostgres(cfg *config.Config) *EmployeeRepositoryPostgres {
	logger.Debug("Initializing EmployeeRepositoryPostgres with database connection")
	dbUrl := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.DBName,
	)
	logger.Debug("Database connection URL: %s", dbUrl)

	db, err := sql.Open("postgres", dbUrl)
	if err != nil {
		logger.Error("Failed to connect to database: %v", err)
	}
	logger.Info("Connected to PostgreSQL database %s at %s", cfg.Postgres.DBName, dbUrl)
	return &EmployeeRepositoryPostgres{db: db}
}

func (r *EmployeeRepositoryPostgres) CreateEmployee(employee *domain.Employee) error {
	logger.Debug("Creating employee with TGID %d and TGName %s", employee.TGID, employee.TGName)

	_, err := r.db.Exec("INSERT INTO employees (tg_name, tg_id, created_at, is_blocked) VALUES ($1, $2, NOW(), $3)",
		employee.TGName, employee.TGID, employee.IsBlocked)
	return err
}

func (r *EmployeeRepositoryPostgres) CreateEmployeeRequest(employee *domain.Employee) error {
	logger.Debug("Creating employee request for employee ID %d", employee.ID)

	_, err := r.db.Exec("INSERT INTO employee_requests (employee_id, request_info, created_at, status) VALUES ($1, $2, NOW(), $3)",
		employee.ID, "Request Info", "Pending")
	return err
}

func (r *EmployeeRepositoryPostgres) GetEmployeeRequestByID(employeeID int64) (*domain.EmployeeRequest, error) {
	logger.Debug("Fetching employee request for employee ID %d", employeeID)

	var request domain.EmployeeRequest
	err := r.db.QueryRow("SELECT id, employee_id, created_at, status FROM employee_requests WHERE employee_id = $1", employeeID).Scan(
		&request.ID,
		&request.EmployeeID,
		&request.CreatedAt,
		&request.Status,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No request found
		}
		return nil, err
	}
	return &request, nil
}

func (r *EmployeeRepositoryPostgres) GetPendingRequests(limit int) ([]domain.EmployeeRequest, error) {
	logger.Debug("Fetching pending employee requests with limit %d", limit)

	rows, err := r.db.Query("SELECT id, employee_id, created_at, status FROM employee_requests WHERE status = 'Pending' LIMIT $1", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var requests []domain.EmployeeRequest
	for rows.Next() {
		var request domain.EmployeeRequest
		if err := rows.Scan(&request.ID, &request.EmployeeID, &request.CreatedAt, &request.Status); err != nil {
			return nil, err
		}
		requests = append(requests, request)
	}
	return requests, nil
}

func (r *EmployeeRepositoryPostgres) GetEmployeeByTGID(tgID int64) (*domain.Employee, error) {
	logger.Debug("Fetching employee by TGID %d", tgID)

	var employee domain.Employee
	err := r.db.QueryRow("SELECT id, tg_name, tg_id, created_at, is_blocked FROM employees WHERE tg_id = $1", tgID).Scan(
		&employee.ID,
		&employee.TGName,
		&employee.TGID,
		&employee.CreatedAt,
		&employee.IsBlocked,
	)
	if err != nil {
		return nil, err
	}
	return &employee, nil
}

func (r *EmployeeRepositoryPostgres) GetEmployeesByIDs(tgIDs []int64) ([]domain.Employee, error) {
	logger.Debug("Fetching employees by TGIDs %v", tgIDs)

	query := "SELECT id, tg_name, tg_id, created_at, is_blocked FROM employees WHERE tg_id = ANY($1)"
	rows, err := r.db.Query(query, pq.Array(tgIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []domain.Employee
	for rows.Next() {
		var employee domain.Employee
		if err := rows.Scan(&employee.ID, &employee.TGName, &employee.TGID, &employee.CreatedAt, &employee.IsBlocked); err != nil {
			return nil, err
		}
		employees = append(employees, employee)
	}
	return employees, nil
}

func (r *EmployeeRepositoryPostgres) UpdateEmployeeRequestStatus(requestID int, status string) error {
	logger.Debug("Updating employee request status for request ID %d to status %s", requestID, status)

	_, err := r.db.Exec("UPDATE employee_requests SET status = $1 WHERE id = $2", status, requestID)
	return err
}
