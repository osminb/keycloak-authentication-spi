package service

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"backend/internal/domain"
)

type MockUsersRepository struct {
	mock.Mock
}

func (m *MockUsersRepository) Create(user *domain.User) (*domain.User, error) {
	args := m.Called(user)
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUsersRepository) GetByID(id string) (*domain.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func TestLoginService_Create_Success(t *testing.T) {
	mockRepo := new(MockUsersRepository)
	service := NewLoginService(mockRepo)

	username := "testuser"
	password := "testpass"
	
	mockRepo.On("Create", mock.AnythingOfType("*domain.User")).Return(&domain.User{}, nil)

	result, err := service.Create(username, password)

	assert.NoError(t, err)
	assert.NotEmpty(t, result)
	mockRepo.AssertExpectations(t)
	
	mockRepo.AssertCalled(t, "Create", mock.MatchedBy(func(user *domain.User) bool {
		return user.Name == username && user.ID != ""
	}))
}

func TestLoginService_Create_RepositoryError(t *testing.T) {
	mockRepo := new(MockUsersRepository)
	service := NewLoginService(mockRepo)

	username := "testuser"
	password := "testpass"
	expectedError := errors.New("repository error")
	
	mockRepo.On("Create", mock.AnythingOfType("*domain.User")).Return((*domain.User)(nil), expectedError)

	result, err := service.Create(username, password)

	assert.Error(t, err)
	assert.Empty(t, result)
	assert.Equal(t, expectedError, err)
	mockRepo.AssertExpectations(t)
}

func TestLoginService_GetUser_Success(t *testing.T) {
	mockRepo := new(MockUsersRepository)
	service := NewLoginService(mockRepo)

	sessionToken := "test-session"
	expectedUser := &domain.User{
		ID:   sessionToken,
		Name: "testuser",
	}
	
	mockRepo.On("GetByID", sessionToken).Return(expectedUser, nil)

	result, err := service.GetUser(sessionToken)

	assert.NoError(t, err)
	assert.Equal(t, expectedUser.ID, result.ID)
	assert.Equal(t, expectedUser.Name, result.Name)
	mockRepo.AssertExpectations(t)
}

func TestLoginService_GetUser_RepositoryError(t *testing.T) {
	mockRepo := new(MockUsersRepository)
	service := NewLoginService(mockRepo)

	sessionToken := "test-session"
	expectedError := errors.New("repository error")
	
	mockRepo.On("GetByID", sessionToken).Return((*domain.User)(nil), expectedError)

	result, err := service.GetUser(sessionToken)

	assert.Error(t, err)
	assert.Equal(t, domain.User{}, result)
	assert.Equal(t, expectedError, err)
	mockRepo.AssertExpectations(t)
}

func TestLoginService_GetUser_NilUser(t *testing.T) {
	mockRepo := new(MockUsersRepository)
	service := NewLoginService(mockRepo)

	sessionToken := "test-session"
	
	mockRepo.On("GetByID", sessionToken).Return((*domain.User)(nil), nil)

	result, err := service.GetUser(sessionToken)

	assert.Error(t, err)
	assert.Equal(t, domain.User{}, result)
	assert.Equal(t, "user not found", err.Error())
	mockRepo.AssertExpectations(t)
}
