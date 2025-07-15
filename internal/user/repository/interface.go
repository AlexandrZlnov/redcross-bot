package repository

import (
	"context"
)

type EmployeeRepository interface {
	GetByTGID(ctx context.Context, TGID int64) (*Employee, error)
	ExistRequest(ctx context.Context, TGID int64) (bool, error)
	FindRequest(ctx context.Context, TGID int64) (*Request, error)
	CreateRequest(ctx context.Context, request *Request) error
	GetPendingRequests(limit int) ([]*Request, error)
	Create(ctx context.Context, employee *Employee) error
	UpdateStatus(ctx context.Context, TGID int64, status UserStatus) error

	//CreateEmployee(employee *domain.Employee) error
	//GetEmployeeRequestByID(employeeID int64) (*domain.EmployeeRequest, error)
	//GetPendingRequests(limit int) ([]domain.EmployeeRequest, error)
	//GetEmployeesByIDs(tgIDs []int64) ([]domain.Employee, error)
	//UpdateEmployeeRequestStatus(requestID int, status string) error
}
