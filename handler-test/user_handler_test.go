package handler

import (
	"assignment/handler"
	"assignment/logger"
	"assignment/mocks"
	"assignment/model"
	"assignment/repository"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)


func setupRouter(handler *handler.UserHandler) *gin.Engine {
	r := gin.Default()
	r.POST("/users", handler.CreateUser)
	r.GET("/users/:id", handler.GetUser)
	return r
}

func TestCreateUser_Success(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	log := logger.NewLogger()
	handler := handler.NewUserHandler(mockRepo, log)
	router := setupRouter(handler)

	user := &model.User{ID: "1", Name: "Arsyad", Email: "arsyad@example.com"}

	mockRepo.On("Create", user).Return(nil)

	body, _ := json.Marshal(user)
	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	require.Equal(t, http.StatusCreated, resp.Code)
	mockRepo.AssertExpectations(t)
}

func TestCreateUser_Duplicate(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	log := logger.NewLogger()
	handler := handler.NewUserHandler(mockRepo, log)
	router := setupRouter(handler)

	user := &model.User{ID: "1", Name: "Arsyad", Email: "arsyad@example.com"}

	mockRepo.On("Create", user).Return(repository.ErrUserExists)

	body, _ := json.Marshal(user)
	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	require.Equal(t, http.StatusConflict, resp.Code)
	mockRepo.AssertExpectations(t)
}

func TestGetUser_Success(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	log := logger.NewLogger()
	handler := handler.NewUserHandler(mockRepo, log)
	router := setupRouter(handler)

	user := &model.User{ID: "1", Name: "Arsyad", Email: "arsyad@example.com"}

	mockRepo.On("GetByID", "1").Return(user, nil)

	req, _ := http.NewRequest("GET", "/users/1", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	require.Equal(t, http.StatusOK, resp.Code)
	mockRepo.AssertExpectations(t)
}

func TestGetUser_NotFound(t *testing.T) {
	mockRepo := new(mocks.MockUserRepository)
	log := logger.NewLogger()
	handler := handler.NewUserHandler(mockRepo, log)
	router := setupRouter(handler)

	mockRepo.On("GetByID", "1").Return(nil, repository.ErrUserNotFound)

	req, _ := http.NewRequest("GET", "/users/1", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	require.Equal(t, http.StatusNotFound, resp.Code)
	mockRepo.AssertExpectations(t)
}
