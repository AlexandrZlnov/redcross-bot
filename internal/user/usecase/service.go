package usecase

import (
	"context"

	"rrc-bot/internal/user/repository"
)

type Service struct {
	repo repository.EmployeeRepository
	// todo: add memcached for user and statuses
}

type UserService interface {
	ExistRequest(ctx context.Context, TGID int64) (bool, error)
	CreateRequest(ctx context.Context, TGID int64, name, message string) error
	CheckOrRequestAccess(ctx context.Context, TGID int64, tgName string) (status repository.UserStatus, err error)
	GetPendingRequests(ctx context.Context, limit int) ([]*repository.Request, error)
	ApproveRequest(ctx context.Context, TGID int64, TGName string) error
	DeclineRequest(ctx context.Context, TGID int64, TGName string) error
	FindRequest(ctx context.Context, TGID int64) (*repository.Request, error)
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

func (s *Service) GetPendingRequests(ctx context.Context, limit int) ([]*repository.Request, error) {
	requests, err := s.repo.GetPendingRequests(limit)
	if err != nil {
		return nil, err
	}

	return requests, nil
}

func (s *Service) ApproveRequest(ctx context.Context, TGID int64, TGName string) error {
	// todo: добавить транзакцию тут

	err := s.repo.Create(ctx, &repository.Employee{
		TGName:    TGName,
		TGID:      TGID,
		IsBlocked: false,
	})

	if err != nil {
		return err
	}

	err = s.repo.UpdateStatus(ctx, TGID, repository.Approved)

	return err
}

func (s *Service) DeclineRequest(ctx context.Context, TGID int64, TGName string) error {
	// todo: добавить транзакцию тут

	err := s.repo.Create(ctx, &repository.Employee{
		TGName:    TGName,
		TGID:      TGID,
		IsBlocked: true,
	})

	if err != nil {
		return err
	}

	err = s.repo.UpdateStatus(ctx, TGID, repository.Denied)

	return err
}

func (s *Service) FindRequest(ctx context.Context, TGID int64) (*repository.Request, error) {
	return s.repo.FindRequest(ctx, TGID)
}
