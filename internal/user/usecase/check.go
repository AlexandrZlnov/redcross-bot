package usecase

import (
	"context"

	"rrc-bot/internal/user/repository"
)

func (s *Service) CheckOrRequestAccess(ctx context.Context, tgID int64, tgName string) (status repository.UserStatus, err error) {
	employee, err := s.repo.GetByTGID(ctx, tgID)
	if err != nil {
		return "", err
	}

	existRequest, err := s.repo.FindRequest(ctx, tgID)
	if err != nil {
		return "", err
	}

	switch {
	case employee != nil && !employee.IsBlocked:
		return repository.Granted, nil
	case employee == nil || employee.IsBlocked:
		return repository.Blocked, nil
	default:
		//none
	}

	switch existRequest.Status {
	case "Pending":
		return repository.Pending, nil
	case "Approved":
		return repository.Approved, nil
	default:
		return repository.Denied, nil
	}
}
