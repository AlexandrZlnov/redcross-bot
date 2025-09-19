package repository

import (
	"regexp"
	"testing"
	"time"

	"rrc-bot/internal/config"
	"rrc-bot/internal/user/domain"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestCreateEmployee(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	cfg := &config.Config{Postgres: config.PostgresConfig{Host: "localhost", Port: 5432, DBName: "testdb", User: "testuser", Password: "testpass"}}
	repo := NewEmployeeRepositoryPostgres(cfg)

	employee := &domain.Employee{TGName: "test", TGID: 123, IsBlocked: false}
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO employees (tg_name, tg_id, created_at, is_blocked) VALUES ($1, $2, NOW(), $3)")).
		WithArgs(employee.TGName, employee.TGID, employee.IsBlocked).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.CreateEmployee(employee)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCreateEmployeeRequest(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()
	cfg := &config.Config{Postgres: config.PostgresConfig{Host: "localhost", Port: 5432, DBName: "testdb", User: "testuser", Password: "testpass"}}
	repo := NewEmployeeRepositoryPostgres(cfg)

	employee := &domain.Employee{ID: 1}
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO employee_requests (employee_id, request_info, created_at, status) VALUES ($1, $2, NOW(), $3)")).
		WithArgs(employee.ID, "Request Info", "Pending").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.CreateEmployeeRequest(employee)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetEmployeeRequestByID(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()
	cfg := &config.Config{Postgres: config.PostgresConfig{Host: "localhost", Port: 5432, DBName: "testdb", User: "testuser", Password: "testpass"}}
	repo := NewEmployeeRepositoryPostgres(cfg)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "employee_id", "created_at", "status"}).
		AddRow(1, 2, now, "Pending")
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, employee_id, created_at, status FROM employee_requests WHERE employee_id = $1")).
		WithArgs(int64(2)).WillReturnRows(rows)

	req, err := repo.GetEmployeeRequestByID(2)
	assert.NoError(t, err)
	assert.NotNil(t, req)
	assert.Equal(t, int64(2), req.EmployeeID)
	assert.Equal(t, "Pending", req.Status)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetPendingRequests(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()
	cfg := &config.Config{Postgres: config.PostgresConfig{Host: "localhost", Port: 5432, DBName: "testdb", User: "testuser", Password: "testpass"}}
	repo := NewEmployeeRepositoryPostgres(cfg)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "employee_id", "created_at", "status"}).
		AddRow(1, 2, now, "Pending").
		AddRow(2, 3, now, "Pending")
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, employee_id, created_at, status FROM employee_requests WHERE status = 'Pending' LIMIT $1")).
		WithArgs(10).WillReturnRows(rows)

	requests, err := repo.GetPendingRequests(10)
	assert.NoError(t, err)
	assert.Len(t, requests, 2)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetEmployeeByTGID(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()
	cfg := &config.Config{Postgres: config.PostgresConfig{Host: "localhost", Port: 5432, DBName: "testdb", User: "testuser", Password: "testpass"}}
	repo := NewEmployeeRepositoryPostgres(cfg)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "tg_name", "tg_id", "created_at", "is_blocked"}).
		AddRow(1, "test", 123, now, false)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, tg_name, tg_id, created_at, is_blocked FROM employees WHERE tg_id = $1")).
		WithArgs(int64(123)).WillReturnRows(rows)

	emp, err := repo.GetEmployeeByTGID(123)
	assert.NoError(t, err)
	assert.NotNil(t, emp)
	assert.Equal(t, int64(123), emp.TGID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetEmployeesByIDs(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()
	cfg := &config.Config{Postgres: config.PostgresConfig{Host: "localhost", Port: 5432, DBName: "testdb", User: "testuser", Password: "testpass"}}
	repo := NewEmployeeRepositoryPostgres(cfg)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "tg_name", "tg_id", "created_at", "is_blocked"}).
		AddRow(1, "test1", 123, now, false).
		AddRow(2, "test2", 456, now, true)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, tg_name, tg_id, created_at, is_blocked FROM employees WHERE tg_id = ANY($1)")).
		WithArgs(sqlmock.AnyArg()).WillReturnRows(rows)

	emps, err := repo.GetEmployeesByIDs([]int64{123, 456})
	assert.NoError(t, err)
	assert.Len(t, emps, 2)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateEmployeeRequestStatus(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()
	cfg := &config.Config{Postgres: config.PostgresConfig{Host: "localhost", Port: 5432, DBName: "testdb", User: "testuser", Password: "testpass"}}
	repo := NewEmployeeRepositoryPostgres(cfg)

	mock.ExpectExec(regexp.QuoteMeta("UPDATE employee_requests SET status = $1 WHERE id = $2")).
		WithArgs("Approved", 1).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.UpdateEmployeeRequestStatus(1, "Approved")
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
