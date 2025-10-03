// todo переделать тесты под новые методы
package usecase

import (
	"context"
	"errors"
	"rrc-bot/internal/user/repository"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockEmployeeRepository struct {
	mock.Mock
}

var _ repository.EmployeeRepository = &MockEmployeeRepository{}

func (m *MockEmployeeRepository) GetByTGID(ctx context.Context, tgID int64) (*repository.Employee, error) {
	args := m.Called(ctx, tgID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Employee), args.Error(1)
}

func (m *MockEmployeeRepository) Create(ctx context.Context, employee *repository.Employee) error {
	args := m.Called(ctx, employee)
	return args.Error(0)
}

func (m *MockEmployeeRepository) CreateRequest(ctx context.Context, request *repository.Request) error {
	args := m.Called(ctx, request)
	return args.Error(0)
}

func (m *MockEmployeeRepository) GetEmployeeRequestByID(employeeID int64) (*repository.Request, error) {
	args := m.Called(employeeID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Request), args.Error(1)
}

func (m *MockEmployeeRepository) GetPendingRequests(limit int) ([]*repository.Request, error) {
	args := m.Called(limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.Request), args.Error(1)
}

func (m *MockEmployeeRepository) GetEmployeesByIDs(ids []int64) ([]repository.Employee, error) {
	args := m.Called(ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]repository.Employee), args.Error(1)
}

func (m *MockEmployeeRepository) UpdateStatus(ctx context.Context, TGID int64, status repository.UserStatus) error {
	args := m.Called(ctx, TGID, status)
	return args.Error(0)
}

func (m *MockEmployeeRepository) ExistRequest(ctx context.Context, TGID int64) (bool, error) {
	args := m.Called(ctx, TGID)
	return args.Bool(0), args.Error(1)
}

func (m *MockEmployeeRepository) FindRequest(ctx context.Context, TGID int64) (*repository.Request, error) {
	args := m.Called(ctx, TGID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Request), args.Error(1)
}

// ---------------- Tests ----------------

func TestCheckOrRequestAccess(t *testing.T) {
	t.Run("Employee not found, request access", func(t *testing.T) {
		mockRepo := new(MockEmployeeRepository)
		service := NewService(mockRepo)
		ctx := context.Background()
		tgID := int64(12345)
		tgName := "test_user"

		// Мок на получение сотрудника — нет такого
		mockRepo.On("GetByTGID", mock.Anything, tgID).Return(nil, nil)

		// Мок на создание нового сотрудника, проверяем поля
		mockRepo.On("Create", mock.Anything, mock.MatchedBy(func(e *repository.Employee) bool {
			return e.TGID == tgID && e.TGName == tgName
		})).Return(nil)

		// Мок на создание запроса, проверяем TGID
		mockRepo.On("CreateRequest", mock.Anything, mock.MatchedBy(func(r *repository.Request) bool {
			return r.TGID == tgID
		})).Return(nil)

		// Мок на FindRequest
		mockRepo.On("FindRequest", mock.Anything, tgID).Return(nil, nil)

		status, err := service.CheckOrRequestAccess(ctx, tgID, tgName)
		assert.NoError(t, err)
		assert.Equal(t, repository.UserStatus("Requested"), status)

		mockRepo.AssertCalled(t, "Create", mock.Anything, mock.Anything)
		mockRepo.AssertCalled(t, "CreateRequest", mock.Anything, mock.Anything)
	})

	t.Run("Employee found, access blocked", func(t *testing.T) {
		mockRepo := new(MockEmployeeRepository)
		service := NewService(mockRepo)
		ctx := context.Background()
		tgID := int64(12345)

		// Сотрудник найден и заблокирован
		mockRepo.On("GetByTGID", mock.Anything, tgID).Return(&repository.Employee{
			ID:        1,
			TGID:      tgID,
			IsBlocked: true,
		}, nil)

		mockRepo.On("FindRequest", mock.Anything, tgID).Return(nil, nil)

		status, err := service.CheckOrRequestAccess(ctx, tgID, "blocked_user")
		assert.NoError(t, err)
		assert.Equal(t, repository.UserStatus("Blocked"), status)

		mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockRepo.AssertNotCalled(t, "CreateRequest", mock.Anything, mock.Anything)
	})

	t.Run("Employee found, request approved", func(t *testing.T) {
		mockRepo := new(MockEmployeeRepository)
		service := NewService(mockRepo)
		ctx := context.Background()
		tgID := int64(12345)

		// Сотрудник найден
		mockRepo.On("GetByTGID", mock.Anything, tgID).Return(&repository.Employee{
			ID:     1,
			TGID:   tgID,
			TGName: "approved_user",
		}, nil)

		// Возвращаем запрос с Approved статусом
		mockRepo.On("GetEmployeeRequestByID", int64(1)).Return(&repository.Request{
			Status: "Approved",
		}, nil)

		status, err := service.CheckOrRequestAccess(ctx, tgID, "approved_user")
		assert.NoError(t, err)
		assert.Equal(t, repository.UserStatus("Approved"), status)
	})
}

func TestGetPendingRequests(t *testing.T) {
	mockRepo := new(MockEmployeeRepository)
	service := NewService(mockRepo)
	ctx := context.Background()

	t.Run("Get pending requests successfully", func(t *testing.T) {
		mockRepo.On("GetPendingRequests", 10).Return([]*repository.Request{
			{TGID: 1}, {TGID: 2},
		}, nil)
		mockRepo.On("GetEmployeesByIDs", []int64{1, 2}).Return([]repository.Employee{
			{ID: 1, TGName: "user1"}, {ID: 2, TGName: "user2"},
		}, nil)

		requests, err := service.GetPendingRequests(ctx, 10)
		assert.NoError(t, err)
		assert.Len(t, requests, 2)
	})
}

func TestApproveRequest(t *testing.T) {
	t.Run("Approve request successfully", func(t *testing.T) {
		mockRepo := new(MockEmployeeRepository)
		service := NewService(mockRepo)
		ctx := context.Background()
		tgID := int64(1)
		status := "Approved"

		mockRepo.On("UpdateStatus", ctx, tgID, repository.UserStatus(status)).Return(nil)

		err := service.ApproveRequest(ctx, tgID, status)
		assert.NoError(t, err)
		mockRepo.AssertCalled(t, "UpdateStatus", ctx, tgID, repository.UserStatus(status))
	})

	t.Run("Error while approving request", func(t *testing.T) {
		mockRepo := new(MockEmployeeRepository)
		service := NewService(mockRepo)
		ctx := context.Background()
		tgID := int64(1)
		status := "Approved"

		mockRepo.On("UpdateStatus", ctx, tgID, repository.UserStatus(status)).Return(errors.New("database error"))

		err := service.ApproveRequest(ctx, tgID, status)
		assert.Error(t, err)
		mockRepo.AssertCalled(t, "UpdateStatus", ctx, tgID, repository.UserStatus(status))
	})
}

func TestDeclineRequest(t *testing.T) {
	t.Run("Decline request successfully", func(t *testing.T) {
		mockRepo := new(MockEmployeeRepository)
		service := NewService(mockRepo)
		ctx := context.Background()
		tgID := int64(1)
		status := "Declined"

		mockRepo.On("UpdateStatus", ctx, tgID, repository.UserStatus(status)).Return(nil)

		err := service.DeclineRequest(ctx, tgID, status)
		assert.NoError(t, err)
		mockRepo.AssertCalled(t, "UpdateStatus", ctx, tgID, repository.UserStatus(status))
	})

	t.Run("Error while declining request", func(t *testing.T) {
		mockRepo := new(MockEmployeeRepository)
		service := NewService(mockRepo)
		ctx := context.Background()
		tgID := int64(1)
		status := "Declined"

		mockRepo.On("UpdateStatus", ctx, tgID, repository.UserStatus(status)).Return(errors.New("database error"))

		err := service.DeclineRequest(ctx, tgID, status)
		assert.Error(t, err)
		mockRepo.AssertCalled(t, "UpdateStatus", ctx, tgID, repository.UserStatus(status))
	})
}
