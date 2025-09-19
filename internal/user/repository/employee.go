package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"rrc-bot/internal/logger"

	"github.com/lib/pq"
)

const (
	findByTgIDQuery = `SELECT id, tg_name, tg_id, is_blocked, created_at, updated_at FROM employee WHERE tg_id = $1`
	insertQuery     = `INSERT INTO employee (tg_name, tg_id, is_blocked) VALUES ($1, $2, $3)`

	existRequest       = `select EXISTS (select * from employee_requests where tg_id = $1)`
	insertRequestQuery = `INSERT INTO employee_requests (tg_id, tg_name, request_info) VALUES ($1, $2, $3)`
	findRequestQuery   = `SELECT id, tg_id, tg_name, request_info, status, created_at, updated_at FROM employee_requests WHERE tg_id = $1`
	findPendingQuery   = `SELECT id, tg_id, tg_name, request_info, status, created_at, updated_at FROM employee_requests WHERE status = 'Pending' LIMIT $1`
	updateStatusQuery  = `UPDATE employee_requests SET status = $1 WHERE tg_id = $2`

	findByTGIDSQuery = `SELECT id, tg_name, tg_id, created_at, is_blocked FROM employee WHERE tg_id = ANY($1)`
)

type Employee struct {
	ID        int64     `db:"id"`
	TGName    string    `db:"tg_name"`
	TGID      int64     `db:"tg_id"`
	IsBlocked bool      `db:"is_blocked"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
type Request struct {
	ID          int64     `db:"id"`
	TGID        int64     `db:"tg_id"`
	TGName      string    `db:"tg_name"`
	Status      string    `db:"status"`
	RequestInfo string    `db:"request_info"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

var EmpErrNotFound = errors.New("employee not found")
var EmpRequestErrNotFound = errors.New("employee not found")

func (r *EmployeeRepositoryPostgres) GetByTGID(_ context.Context, tgID int64) (*Employee, error) {
	logger.Debug("Fetching employee by TGID", "tgID", tgID)

	var employee Employee

	err := r.db.QueryRow(findByTgIDQuery, tgID).Scan(
		&employee.ID,
		&employee.TGName,
		&employee.TGID,
		&employee.IsBlocked,
		&employee.CreatedAt,
		&employee.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, EmpErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return &employee, nil
}

func (r *EmployeeRepositoryPostgres) ExistRequest(_ context.Context, TGID int64) (bool, error) {
	var exist bool

	err := r.db.QueryRow(existRequest, TGID).Scan(&exist)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return exist, EmpRequestErrNotFound // No request found
		}

		return exist, err
	}

	return exist, nil
}

func (r *EmployeeRepositoryPostgres) CreateRequest(_ context.Context, employee *Request) error {
	logger.Debug("Creating employee request for employee ID", "employee_ID", employee.ID)

	_, err := r.db.Exec(insertRequestQuery, employee.TGID, employee.TGName, employee.RequestInfo)

	return err
}

func (r *EmployeeRepositoryPostgres) FindRequest(_ context.Context, TGID int64) (*Request, error) {
	logger.Debug("Fetching employee request for employee ID", "TGID", TGID)

	var request Request
	err := r.db.QueryRow(findRequestQuery, TGID).Scan(
		&request.ID,
		&request.TGID,
		&request.TGName,
		&request.RequestInfo,
		&request.Status,
		&request.CreatedAt,
		&request.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, EmpRequestErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return &request, nil
}

func (r *EmployeeRepositoryPostgres) GetEmployeeRequestByID(employeeID int64) (*Request, error) {
	logger.Debug("Fetching employee request for employee ID", "employee_ID", employeeID)

	var request Request
	err := r.db.QueryRow(findRequestQuery, employeeID).Scan(
		&request.ID,
		&request.TGID,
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

func (r *EmployeeRepositoryPostgres) GetPendingRequests(limit int) ([]*Request, error) {
	logger.Debug("Fetching pending employee requests with limit", "limit", limit)

	rows, err := r.db.Query(findPendingQuery, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var requests []*Request
	for rows.Next() {
		var request Request
		if err := rows.Scan(
			&request.ID,
			&request.TGID,
			&request.TGName,
			&request.RequestInfo,
			&request.Status,
			&request.CreatedAt,
			&request.UpdatedAt,
		); err != nil {
			return nil, err
		}

		requests = append(requests, &request)
	}

	return requests, nil
}

func (r *EmployeeRepositoryPostgres) GetEmployeesByIDs(tgIDs []int64) ([]Employee, error) {
	logger.Debug("Fetching employees by TGIDs", "tgIDs", tgIDs)

	rows, err := r.db.Query(findByTGIDSQuery, pq.Array(tgIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []Employee
	for rows.Next() {
		var employee Employee
		if err := rows.Scan(&employee.ID, &employee.TGName, &employee.TGID, &employee.CreatedAt, &employee.IsBlocked); err != nil {
			return nil, err
		}
		employees = append(employees, employee)
	}

	return employees, nil
}

func (r *EmployeeRepositoryPostgres) Create(ctx context.Context, employee *Employee) error {
	logger.Debug("Creating employee with TGID and TGName", "TGID", employee.TGID, "TGName", employee.TGName)

	_, err := r.db.Exec(insertQuery, employee.TGName, employee.TGID, employee.IsBlocked) // todo: add transaction

	return err
}

func (r *EmployeeRepositoryPostgres) UpdateStatus(ctx context.Context, TGID int64, status UserStatus) error {
	logger.Debug("Updating employee request status for TGID to status", "TGID", TGID, "status", status)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		logger.Error("Failed to begin transaction", err)
		return err
	}

	defer func() {
		if err != nil {
			if rbErr := tx.Rollback(); rbErr != nil {
				logger.Error("Transaction rollback failed", rbErr)
			}
		}
	}()

	_, err = tx.Exec(updateStatusQuery, status, TGID)

	if err = tx.Commit(); err != nil {
		logger.Error("Transaction commit failed", err)
		return err
	}

	return nil
}
