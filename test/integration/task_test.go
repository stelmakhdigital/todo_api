package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stelmakhdigital/todo_api/internal/handlers"
	"github.com/stelmakhdigital/todo_api/internal/models"
	"github.com/stelmakhdigital/todo_api/internal/repository"
	"github.com/stelmakhdigital/todo_api/internal/service"
	"github.com/stelmakhdigital/todo_api/internal/utils"
	"github.com/stelmakhdigital/todo_api/test/fixture"
	"github.com/stelmakhdigital/todo_api/test/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

// TaskApiTestSuite - общая конфигурация для набора тестов
type TaskApiTestSuite struct {
	suite.Suite
	dataBase *mocks.MockMemmory
	storage  repository.Storage
	service  service.TaskService
	handler  *handlers.TaskHandler
}

// SetupSuite - выполняется единожды перед всеми тестами
func (s *TaskApiTestSuite) SetupSuite() {
	// NotImplemented
}

// SetupTest - выполняется перед каждым тестом
func (s *TaskApiTestSuite) SetupTest() {
	s.dataBase = new(mocks.MockMemmory)
	s.storage = repository.NewStorage(s.dataBase)
	s.service = service.NewTaskService(s.storage)
	s.handler = handlers.NewTaskHandler(s.service)
}

// TearDownTest - очистка после каждого теста
func (s *TaskApiTestSuite) TearDownTest() {
	s.dataBase.AssertExpectations(s.T())
}

func (s *TaskApiTestSuite) TestGetAllTasks() {
	tests := []struct {
		name           string
		mockSetup      func()
		expectedStatus int
		checkResponse  func(t *testing.T, body *bytes.Buffer)
		cancelContext  bool
	}{
		{
			name: "Success - get all tasks",
			mockSetup: func() {
				expectedTasks := fixture.ManyTasksFixturesForGetAll()
				s.dataBase.On("GetAll", mock.Anything).Return(expectedTasks).Once()
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body *bytes.Buffer) {
				var responseTasks []models.Task
				expectedTasks := fixture.ManyTasksFixturesForGetAll()
				err := json.NewDecoder(body).Decode(&responseTasks)
				s.NoError(err)
				s.Equal(expectedTasks, responseTasks)
				s.Len(responseTasks, len(expectedTasks))
			},
		},
		{
			name: "Success - empty tasks list",
			mockSetup: func() {
				s.dataBase.On("GetAll", mock.Anything).Return([]models.Task{}).Once()
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body *bytes.Buffer) {
				var responseTasks []models.Task
				err := json.NewDecoder(body).Decode(&responseTasks)
				s.NoError(err)
				s.Empty(responseTasks)
			},
		},
		{
			name: "Failure - cancelled context",
			mockSetup: func() {
				// мок не нужен, тест не дойдет до БД
			},
			expectedStatus: http.StatusRequestTimeout,
			checkResponse: func(t *testing.T, body *bytes.Buffer) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Equal("request cancelled", strings.ToLower(errorResp.Message))
			},
			cancelContext: true,
		},
	}
	for _, tt := range tests {
		s.Run(tt.name, func() {
			tt.mockSetup()
			ctx := context.Background()
			if tt.cancelContext {
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			}
			request := httptest.NewRequest("GET", fixture.ApiV1RootPathFixture()+"/tasks", nil).WithContext(ctx)
			responseWriter := httptest.NewRecorder()
			s.handler.GetAllTasks(responseWriter, request)

			s.Equal(tt.expectedStatus, responseWriter.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(s.T(), responseWriter.Body)
			}
		})
	}
}

func (s *TaskApiTestSuite) TestPostCreateTask() {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func()
		expectedStatus int
		checkResponse  func(t *testing.T, body *bytes.Buffer)
		cancelContext  bool
	}{
		{
			name:        "Success - create task",
			requestBody: fixture.TaskFixtureForCreate(),
			mockSetup: func() {
				expectedTask := fixture.CreatedTaskFixture()
				s.dataBase.On("Create", mock.AnythingOfType("models.RequestCreateTask")).Return(expectedTask, nil)
			},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, body *bytes.Buffer) {
				var createdTask models.Task
				expectedTask := *fixture.CreatedTaskFixture()
				err := json.NewDecoder(body).Decode(&createdTask)
				s.NoError(err)
				s.Equal(expectedTask.ID, createdTask.ID)
				s.Equal(expectedTask.Title, createdTask.Title)
				s.Equal(expectedTask.Description, createdTask.Description)
				s.Equal(models.StatusPending, createdTask.Status)
			},
		},
		{
			name:        "Failure - invalid JSON",
			requestBody: "invalid json string", // невалидный JSON
			mockSetup: func() {
				// мок не нужен, не дойдет до БД
			},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, body *bytes.Buffer) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "invalid json")
			},
		},
		{
			name:        "Failure - validation error",
			requestBody: map[string]string{"title": ""},
			mockSetup: func() {
				// мок не нужен, не дойдет до БД
			},
			expectedStatus: http.StatusUnprocessableEntity,
			checkResponse: func(t *testing.T, body *bytes.Buffer) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "ошибка в заголовке задачи (допустимо от 3 до 100 символов)")
			},
		},
		{
			name:        "Failure - cancelled context",
			requestBody: fixture.TaskFixtureForCreate(),
			mockSetup: func() {
				// мок не нужен
			},
			cancelContext:  true,
			expectedStatus: http.StatusRequestTimeout,
			checkResponse: func(t *testing.T, body *bytes.Buffer) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "cancelled")
			},
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			tt.mockSetup()
			var bodyReader *bytes.Reader
			if str, ok := tt.requestBody.(string); ok {
				// Невалидный JSON
				bodyReader = bytes.NewReader([]byte(str))
			} else {
				// Валидный JSON
				jsonData, _ := json.Marshal(tt.requestBody)
				bodyReader = bytes.NewReader(jsonData)
			}
			ctx := context.Background()
			if tt.cancelContext {
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			}
			request := httptest.NewRequest("POST", fixture.ApiV1RootPathFixture()+"/tasks", bodyReader).WithContext(ctx)
			responseWriter := httptest.NewRecorder()
			s.handler.CreateTask(responseWriter, request)

			s.Equal(tt.expectedStatus, responseWriter.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(s.T(), responseWriter.Body)
			}
		})
	}
}

// TestTaskHandlerSuite - обертка для запуска набора тестов
func TestTaskHandlerSuite(t *testing.T) {
	suite.Run(t, new(TaskApiTestSuite))
}
