package repository

import "rrc-bot/internal/user/domain"

type EmployeeRepository interface {
	CreateEmployee(employee *domain.Employee) error
	CreateEmployeeRequest(employee *domain.Employee) error
	GetEmployeeRequestByID(employeeID int64) (*domain.EmployeeRequest, error)
	GetPendingRequests(limit int) ([]domain.EmployeeRequest, error)
	GetEmployeeByTGID(tgID int64) (*domain.Employee, error)
	GetEmployeesByIDs(tgIDs []int64) ([]domain.Employee, error)
	UpdateEmployeeRequestStatus(requestID int, status string) error
}
