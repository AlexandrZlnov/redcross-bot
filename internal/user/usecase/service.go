package usecase

import (
	"context"

	"rrc-bot/internal/user/domain"
	"rrc-bot/internal/user/repository"
)

type Service struct {
	repo repository.EmployeeRepository
	// todo: add memcached for user and statuses
}

type UserService interface {
	ExistRequest(ctx context.Context, TGID int64) (bool, error)
	CreateRequest(ctx context.Context, TGID int64, name, message string) error
	CheckOrRequestAccess(ctx context.Context, TGID int64, tgName string) (status UserStatus, err error)

	// scheduler
	GetPendingRequests(ctx context.Context, limit int) ([]*domain.EmployeeRequest, error)
	ApproveRequest(ctx context.Context, requestID int) error
	DeclineRequest(ctx context.Context, requestID int) error
}

func NewService(repo repository.EmployeeRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ExistRequest(ctx context.Context, TGID int64) (bool, error) {
	return s.repo.ExistRequest(ctx, TGID)
}

func (s *Service) CreateRequest(ctx context.Context, TGID int64, name, message string) error {
	return s.repo.CreateRequest(ctx, &repository.Request{
		TGID:        TGID,
		TGName:      name,
		RequestInfo: message,
	})
}

// todo: refactoring, remove use form method
func (s *Service) GetPendingRequests(ctx context.Context, limit int) ([]*domain.EmployeeRequest, error) {
	//requests, err := s.repo.GetPendingRequests(limit)
	//if err != nil {
	//	return nil, nil, err
	//}
	//var employeeIDs []int64
	//for _, request := range requests {
	//	employeeIDs = append(employeeIDs, request.EmployeeID)
	//}
	//
	//employees, err := s.repo.GetEmployeesByIDs(employeeIDs)
	//if err != nil {
	//	return nil, nil, err
	//}
	//
	//return requests, employees, nil

	return nil, nil
}

func (s *Service) ApproveRequest(ctx context.Context, requestID int) error {
	//err := s.repo.UpdateEmployeeRequestStatus(requestID, "Approved")
	//if err != nil {
	//	return err
	//}

	return nil
}

func (s *Service) DeclineRequest(ctx context.Context, requestID int) error {
	//err := s.repo.UpdateEmployeeRequestStatus(requestID, "Declined")
	//if err != nil {
	//	return err
	//}

	return nil
}
