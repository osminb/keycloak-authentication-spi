package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"backend/internal/domain"
)

type MockLoginService struct {
	mock.Mock
}

func (m *MockLoginService) Create(username, password string) (string, error) {
	args := m.Called(username, password)
	return args.String(0), args.Error(1)
}

func (m *MockLoginService) GetUser(sessionToken string) (domain.User, error) {
	args := m.Called(sessionToken)
	return args.Get(0).(domain.User), args.Error(1)
}

func TestLoginController_Login_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	mockService := new(MockLoginService)
	controller := NewLoginController(mockService)

	expectedSession := "test-session-id"
	mockService.On("Create", "testuser", "testpass").Return(expectedSession, nil)

	loginData := domain.LoginRequestBody{
		Username: "testuser",
		Password: "testpass",
	}
	jsonData, _ := json.Marshal(loginData)
	
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/login", bytes.NewBuffer(jsonData))
	c.Request.Header.Set("Content-Type", "application/json")

	controller.Login(c)

	assert.Equal(t, http.StatusOK, w.Code)
	
	var response domain.LoginResponseBody
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, expectedSession, response.Session)
	
	mockService.AssertExpectations(t)
}

func TestLoginController_Login_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	mockService := new(MockLoginService)
	controller := NewLoginController(mockService)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/login", bytes.NewBuffer([]byte("invalid json")))
	c.Request.Header.Set("Content-Type", "application/json")

	controller.Login(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response["error"], "invalid character")
}

func TestLoginController_Login_ServiceError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	mockService := new(MockLoginService)
	controller := NewLoginController(mockService)

	mockService.On("Create", "testuser", "testpass").Return("", errors.New("authentication failed"))

	loginData := domain.LoginRequestBody{
		Username: "testuser",
		Password: "testpass",
	}
	jsonData, _ := json.Marshal(loginData)
	
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/login", bytes.NewBuffer(jsonData))
	c.Request.Header.Set("Content-Type", "application/json")

	controller.Login(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Authentication failed", response["error"])
	
	mockService.AssertExpectations(t)
}

func TestLoginController_ValidateSession_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	mockService := new(MockLoginService)
	controller := NewLoginController(mockService)

	expectedUser := domain.User{
		ID:   "test-session",
		Name: "testuser",
	}
	mockService.On("GetUser", "test-session").Return(expectedUser, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/validate?session=test-session", nil)

	controller.ValidateSession(c)

	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "testuser", response["username"])
	
	mockService.AssertExpectations(t)
}

func TestLoginController_ValidateSession_MissingSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	mockService := new(MockLoginService)
	controller := NewLoginController(mockService)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/validate", nil)

	controller.ValidateSession(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Session parameter is required", response["error"])
}

func TestLoginController_ValidateSession_InvalidSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	mockService := new(MockLoginService)
	controller := NewLoginController(mockService)

	mockService.On("GetUser", "invalid-session").Return(domain.User{}, errors.New("user not found"))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/validate?session=invalid-session", nil)

	controller.ValidateSession(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Invalid session", response["error"])
	
	mockService.AssertExpectations(t)
}
