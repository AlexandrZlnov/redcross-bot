package usecase

import (
	"context"
)

func (s *Service) CheckOrRequestAccess(ctx context.Context, tgID int64, tgName string) (status UserStatus, err error) {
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
		return Granted, nil
	case employee == nil || employee.IsBlocked:
		return Blocked, nil
	default:
		//none
	}

	switch existRequest.Status {
	case "Pending":
		return Pending, nil
	case "Approved":
		return Approved, nil
	default:
		return Denied, nil
	}
}
