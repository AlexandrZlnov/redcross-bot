package repository

import (
	"database/sql"
	"errors"

	"rrc-bot/internal/logger"
	"rrc-bot/internal/user/domain"

	"github.com/lib/pq"
)

const (
	insertQuery        = `INSERT INTO employees (tg_name, tg_id, created_at, is_blocked) VALUES ($1, $2, NOW(), $3)`
	insertRequestQuery = `INSERT INTO employee_requests (employee_id, request_info, status) VALUES ($1, $2, $3)`
	getByIdQuery       = `SELECT id, employee_id, created_at, status FROM employee_requests WHERE employee_id = $1`
	findPendingQuery   = `SELECT id, employee_id, created_at, status FROM employee_requests WHERE status = 'Pending' LIMIT $1`
	findByTgIDQuery    = `SELECT id, tg_name, tg_id, created_at, is_blocked FROM employees WHERE tg_id = $1`
	findByTGIDSQuery   = `SELECT id, tg_name, tg_id, created_at, is_blocked FROM employees WHERE tg_id = ANY($1)`
	updateStatusQuery  = `UPDATE employee_requests SET status = $1 WHERE id = $2`
)

func (r *EmployeeRepositoryPostgres) CreateEmployee(employee *domain.Employee) error {
	logger.Debug("Creating employee with TGID %d and TGName %s", employee.TGID, employee.TGName)

	_, err := r.db.Exec(insertQuery, employee.TGName, employee.TGID, employee.IsBlocked)

	return err
}

func (r *EmployeeRepositoryPostgres) CreateEmployeeRequest(employee *domain.Employee) error {
	logger.Debug("Creating employee request for employee ID %d", employee.ID)

	_, err := r.db.Exec(insertRequestQuery, employee.ID, "Request Info", true) // todo: добавить информацию из бота

	return err
}

func (r *EmployeeRepositoryPostgres) GetEmployeeRequestByID(employeeID int64) (*domain.EmployeeRequest, error) {
	logger.Debug("Fetching employee request for employee ID %d", employeeID)

	var request domain.EmployeeRequest
	err := r.db.QueryRow(getByIdQuery, employeeID).Scan(
		&request.ID,
		&request.EmployeeID,
		&request.CreatedAt,
		&request.Status,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // No request found
		}

		return nil, err
	}

	return &request, nil
}

func (r *EmployeeRepositoryPostgres) GetPendingRequests(limit int) ([]domain.EmployeeRequest, error) {
	logger.Debug("Fetching pending employee requests with limit %d", limit)

	rows, err := r.db.Query(findPendingQuery, limit)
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
	err := r.db.QueryRow(findByTgIDQuery, tgID).Scan(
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

	rows, err := r.db.Query(findByTGIDSQuery, pq.Array(tgIDs))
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

	_, err := r.db.Exec(updateStatusQuery, status, requestID)

	return err
}
