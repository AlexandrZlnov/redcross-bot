package usecase

import (
	menurepo "rrc-bot/internal/menu/repository"
	"rrc-bot/internal/user/domain"
	"rrc-bot/internal/user/repository"
)

const (
	StatusApproved  = "Approved"
	StatusPending   = "Pending"
	StatusDeclined  = "Declined"
	StatusRequested = "Access requested"
	StatusGranted   = "Access granted"
	StatusBlocked   = "Access blocked"
)

type Service struct {
	repo     repository.EmployeeRepository
	MenuRepo *menurepo.MenuRepo
}

func NewService(repo repository.EmployeeRepository, menuRepo *menurepo.MenuRepo) *Service {
	return &Service{
		repo:     repo,
		MenuRepo: menuRepo,
	}
}

func (s *Service) CheckOrRequestAccess(tgID int64, tgName string) (status string, err error) {
	employee, err := s.repo.GetEmployeeByTGID(tgID)
	if err != nil {
		return "", err
	}

	if employee == nil {
		newEmployee := &domain.Employee{
			TGName:    tgName,
			TGID:      tgID,
			IsBlocked: false,
		}
		err = s.repo.CreateEmployee(newEmployee)
		if err != nil {
			return "", err
		}
		err = s.repo.CreateEmployeeRequest(newEmployee)
		if err != nil {
			return "", err
		}
		return StatusRequested, nil
	}

	if employee.IsBlocked {
		return StatusBlocked, nil
	}

	employeeRequest, err := s.repo.GetEmployeeRequestByID(employee.ID)
	if err != nil {
		return "", err
	}
	if employeeRequest == nil {
		err = s.repo.CreateEmployeeRequest(employee)
		if err != nil {
			return "", err
		}
		return StatusRequested, nil
	}
	switch employeeRequest.Status {
	case StatusApproved:
		return StatusGranted, nil
	case StatusPending:
		return StatusRequested, nil
	case StatusDeclined:
		return StatusBlocked, nil
	default:
		return StatusBlocked, nil
	}
}

func (s *Service) GetPendingRequests(limit int) ([]domain.EmployeeRequest, []domain.Employee, error) {
	requests, err := s.repo.GetPendingRequests(limit)
	if err != nil {
		return nil, nil, err
	}
	var employeeIDs []int64
	for _, request := range requests {
		employeeIDs = append(employeeIDs, request.EmployeeID)
	}

	employees, err := s.repo.GetEmployeesByIDs(employeeIDs)
	if err != nil {
		return nil, nil, err
	}

	return requests, employees, nil
}

func (s *Service) ApproveRequest(requestID int) error {
	err := s.repo.UpdateEmployeeRequestStatus(requestID, "Approved")
	if err != nil {
		return err
	}
	return nil
}

func (s *Service) DeclineRequest(requestID int) error {
	err := s.repo.UpdateEmployeeRequestStatus(requestID, "Declined")
	if err != nil {
		return err
	}
	return nil
}
