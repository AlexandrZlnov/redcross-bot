package usecase

import (
	"errors"
	"rrc-bot/internal/user/domain"
	"rrc-bot/internal/user/repository"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockEmployeeRepository struct {
	mock.Mock
}

var _ repository.EmployeeRepository = &MockEmployeeRepository{}

func (m *MockEmployeeRepository) GetEmployeeByTGID(tgID int64) (*domain.Employee, error) {
	args := m.Called(tgID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Employee), args.Error(1)
}

func (m *MockEmployeeRepository) CreateEmployee(employee *domain.Employee) error {
	args := m.Called(employee)
	return args.Error(0)
}

func (m *MockEmployeeRepository) CreateEmployeeRequest(employee *domain.Employee) error {
	args := m.Called(employee)
	return args.Error(0)
}

func (m *MockEmployeeRepository) GetEmployeeRequestByID(employeeID int64) (*domain.EmployeeRequest, error) {
	args := m.Called(employeeID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.EmployeeRequest), args.Error(1)
}

func (m *MockEmployeeRepository) GetPendingRequests(limit int) ([]domain.EmployeeRequest, error) {
	args := m.Called(limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.EmployeeRequest), args.Error(1)
}

func (m *MockEmployeeRepository) GetEmployeesByIDs(ids []int64) ([]domain.Employee, error) {
	args := m.Called(ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Employee), args.Error(1)
}

func (m *MockEmployeeRepository) UpdateEmployeeRequestStatus(requestID int, status string) error {
	args := m.Called(requestID, status)
	return args.Error(0)
}

func TestCheckOrRequestAccess(t *testing.T) {

	t.Run("Employee not found, request access", func(t *testing.T) {
		mockRepo := new(MockEmployeeRepository)
		service := NewService(mockRepo)
		tgID := int64(12345)
		tgName := "test_user"

		mockRepo.On("GetEmployeeByTGID", tgID).Return(nil, nil)
		mockRepo.On("CreateEmployee", mock.Anything).Return(nil)
		mockRepo.On("CreateEmployeeRequest", mock.Anything).Return(nil)

		status, err := service.CheckOrRequestAccess(tgID, tgName)
		assert.NoError(t, err)
		assert.Equal(t, "Access requested", status)
		mockRepo.AssertCalled(t, "CreateEmployee", mock.Anything)
		mockRepo.AssertCalled(t, "CreateEmployeeRequest", mock.Anything)
	})

	t.Run("Employee found, access blocked", func(t *testing.T) {
		mockRepo := new(MockEmployeeRepository)
		service := NewService(mockRepo)
		var ID int64 = 1
		var tgID int64 = 12345
		tgName := "blocked_user"

		mockRepo.On("GetEmployeeByTGID", tgID).Return(&domain.Employee{
			ID:        ID,
			TGID:      tgID,
			TGName:    tgName,
			IsBlocked: true,
		}, nil)

		status, err := service.CheckOrRequestAccess(tgID, tgName)
		assert.NoError(t, err)
		assert.Equal(t, "Access blocked", status)
		mockRepo.AssertNotCalled(t, "CreateEmployee", mock.Anything)
		mockRepo.AssertNotCalled(t, "CreateEmployeeRequest", mock.Anything)
	})

	t.Run("Employee found, request approved", func(t *testing.T) {
		mockRepo := new(MockEmployeeRepository)
		service := NewService(mockRepo)
		var ID int64 = 1
		var tgID int64 = 12345
		tgName := "approved_user"

		mockRepo.On("GetEmployeeByTGID", tgID).Return(&domain.Employee{
			ID:     ID,
			TGID:   tgID,
			TGName: tgName,
		}, nil)
		mockRepo.On("GetEmployeeRequestByID", ID).Return(&domain.EmployeeRequest{
			Status: "Approved",
		}, nil)

		status, err := service.CheckOrRequestAccess(tgID, tgName)
		assert.NoError(t, err)
		assert.Equal(t, "Access granted", status)
	})
}

func TestGetPendingRequests(t *testing.T) {
	mockRepo := new(MockEmployeeRepository)
	service := NewService(mockRepo)

	t.Run("Get pending requests successfully", func(t *testing.T) {
		mockRepo.On("GetPendingRequests", 10).Return([]domain.EmployeeRequest{
			{EmployeeID: 1}, {EmployeeID: 2},
		}, nil)
		mockRepo.On("GetEmployeesByIDs", []int64{1, 2}).Return([]domain.Employee{
			{ID: 1, TGName: "user1"}, {ID: 2, TGName: "user2"},
		}, nil)

		requests, employees, err := service.GetPendingRequests(10)
		assert.NoError(t, err)
		assert.Len(t, requests, 2)
		assert.Len(t, employees, 2)
		assert.Equal(t, "user1", employees[0].TGName)
		assert.Equal(t, "user2", employees[1].TGName)
	})
}

func TestApproveRequest(t *testing.T) {

	t.Run("Approve request successfully", func(t *testing.T) {
		mockRepo := new(MockEmployeeRepository)
		service := NewService(mockRepo)
		mockRepo.On("UpdateEmployeeRequestStatus", 1, "Approved").Return(nil)

		err := service.ApproveRequest(1)
		assert.NoError(t, err)
		mockRepo.AssertCalled(t, "UpdateEmployeeRequestStatus", 1, "Approved")
	})

	t.Run("Error while approving request", func(t *testing.T) {
		mockRepo := new(MockEmployeeRepository)
		service := NewService(mockRepo)
		mockRepo.On("UpdateEmployeeRequestStatus", 1, "Approved").Return(errors.New("database error"))

		err := service.ApproveRequest(1)
		assert.Error(t, err)
		mockRepo.AssertCalled(t, "UpdateEmployeeRequestStatus", 1, "Approved")
	})
}

func TestDeclineRequest(t *testing.T) {
	t.Run("Decline request successfully", func(t *testing.T) {
		mockRepo := new(MockEmployeeRepository)
		service := NewService(mockRepo)
		mockRepo.On("UpdateEmployeeRequestStatus", 1, "Declined").Return(nil)

		err := service.DeclineRequest(1)
		assert.NoError(t, err)
		mockRepo.AssertCalled(t, "UpdateEmployeeRequestStatus", 1, "Declined")
	})

	t.Run("Error while declining request", func(t *testing.T) {
		mockRepo := new(MockEmployeeRepository)
		service := NewService(mockRepo)
		mockRepo.On("UpdateEmployeeRequestStatus", 1, "Declined").Return(errors.New("database error"))

		err := service.DeclineRequest(1)
		assert.Error(t, err)
		mockRepo.AssertCalled(t, "UpdateEmployeeRequestStatus", 1, "Declined")
	})
}
