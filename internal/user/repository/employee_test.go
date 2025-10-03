package repository

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
)

func TestCreateEmployee(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewEmployeeRepositoryPostgres(db)
	ctx := context.Background()

	employee := &Employee{TGName: "test", TGID: 123, IsBlocked: false}

	mock.ExpectExec(regexp.QuoteMeta(
		"INSERT INTO employee (tg_name, tg_id, is_blocked) VALUES ($1, $2, $3)")).
		WithArgs(employee.TGName, employee.TGID, employee.IsBlocked).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(ctx, employee)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCreateEmployeeRequest(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewEmployeeRepositoryPostgres(db)
	ctx := context.Background()

	req := &Request{TGID: 123, TGName: "test", RequestInfo: "Request Info"}

	mock.ExpectExec(regexp.QuoteMeta(
		"INSERT INTO employee_requests (tg_id, tg_name, request_info) VALUES ($1, $2, $3)")).
		WithArgs(req.TGID, req.TGName, req.RequestInfo).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.CreateRequest(ctx, req)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFindRequest(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewEmployeeRepositoryPostgres(db)
	ctx := context.Background()

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "tg_id", "tg_name", "request_info", "status", "created_at", "updated_at"}).
		AddRow(1, 123, "test", "Request Info", "Pending", now, now)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT id, tg_id, tg_name, request_info, status, created_at, updated_at FROM employee_requests WHERE tg_id = $1")).
		WithArgs(int64(123)).
		WillReturnRows(rows)

	req, err := repo.FindRequest(ctx, 123)
	assert.NoError(t, err)
	assert.NotNil(t, req)
	assert.Equal(t, int64(123), req.TGID)
	assert.Equal(t, "Pending", req.Status)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetPendingRequests(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewEmployeeRepositoryPostgres(db)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "tg_id", "tg_name", "request_info", "status", "created_at", "updated_at"}).
		AddRow(1, 123, "test", "Req1", "Pending", now, now).
		AddRow(2, 456, "test2", "Req2", "Pending", now, now)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT id, tg_id, tg_name, request_info, status, created_at, updated_at FROM employee_requests WHERE status = 'Pending' LIMIT $1")).
		WithArgs(10).
		WillReturnRows(rows)

	reqs, err := repo.GetPendingRequests(10)
	assert.NoError(t, err)
	assert.Len(t, reqs, 2)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetByTGID(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewEmployeeRepositoryPostgres(db)
	ctx := context.Background()

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "tg_name", "tg_id", "is_blocked", "created_at", "updated_at"}).
		AddRow(1, "test", 123, false, now, now)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT id, tg_name, tg_id, is_blocked, created_at, updated_at FROM employee WHERE tg_id = $1")).
		WithArgs(int64(123)).
		WillReturnRows(rows)

	emp, err := repo.GetByTGID(ctx, 123)
	assert.NoError(t, err)
	assert.NotNil(t, emp)
	assert.Equal(t, int64(123), emp.TGID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetEmployeesByIDs(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewEmployeeRepositoryPostgres(db)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "tg_name", "tg_id", "created_at", "is_blocked"}).
		AddRow(1, "test1", 123, now, false).
		AddRow(2, "test2", 456, now, true)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT id, tg_name, tg_id, created_at, is_blocked FROM employee WHERE tg_id = ANY($1)")).
		WithArgs(pq.Array([]int64{123, 456})).
		WillReturnRows(rows)

	emps, err := repo.GetEmployeesByIDs([]int64{123, 456})
	assert.NoError(t, err)
	assert.Len(t, emps, 2)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateStatus(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewEmployeeRepositoryPostgres(db)
	ctx := context.Background()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE employee_requests SET status = $1 WHERE tg_id = $2")).
		WithArgs("Approved", int64(123)).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = repo.UpdateStatus(ctx, 123, Approved)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
