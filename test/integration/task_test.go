package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/stelmakhdigital/todo_api/configs/logger/console"
	"github.com/stelmakhdigital/todo_api/internal/handlers"
	"github.com/stelmakhdigital/todo_api/internal/models"
	"github.com/stelmakhdigital/todo_api/internal/repository"
	"github.com/stelmakhdigital/todo_api/internal/repository/memory"
	"github.com/stelmakhdigital/todo_api/internal/service"
	"github.com/stelmakhdigital/todo_api/internal/utils"
	"github.com/stelmakhdigital/todo_api/test/fixture"
	"github.com/stretchr/testify/suite"
)

// TaskApiTestSuite - общая конфигурация для набора тестов
type TaskApiTestSuite struct {
	suite.Suite
	dataBase memory.DataBase
	storage  repository.Storage
	service  service.TaskService
	handler  *handlers.TaskHandler
}

// SetupSuite - выполняется единожды перед всеми тестами
func (s *TaskApiTestSuite) SetupSuite() {
	// Инициализация логгера для тестов
	console.InitLogger(10) // debug level
}

// SetupTest - выполняется перед каждым тестом
func (s *TaskApiTestSuite) SetupTest() {}

// SetupSubTest - выполняется перед КАЖДЫМ s.Run()
func (s *TaskApiTestSuite) SetupSubTest() {
	s.dataBase = memory.NewDataBase()
	s.storage = repository.NewStorage(s.dataBase)
	s.service = service.NewTaskService(s.storage)
	s.handler = handlers.NewTaskHandler(s.service, console.Log)
}

// TearDownSubTest - очистка после КАЖДОГО s.Run()
func (s *TaskApiTestSuite) TearDownSubTest() {}

// TearDownTest - очистка после каждого теста
func (s *TaskApiTestSuite) TearDownTest() {}

// TestGetAllTasks - тестирует ручки GET .../tasks для получения всех задач
func (s *TaskApiTestSuite) TestGetAllTasks() {
	tests := []struct {
		name           string
		fixtureBefore  func() []models.Task
		expectedStatus int
		checkResponse  func(t *testing.T, body *bytes.Buffer, expectedTasks []models.Task)
		cancelContext  bool
	}{
		{
			name: "Success - get all tasks",
			fixtureBefore: func() []models.Task {
				tasks, err := fixture.CreateManyTasks(s.dataBase, fixture.ManyTasksForCreate())
				s.NoError(err)
				return tasks
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expectedTasks []models.Task) {
				var responseTasks []models.Task
				err := json.NewDecoder(body).Decode(&responseTasks)
				s.NoError(err)
				s.Len(responseTasks, len(expectedTasks))
				// сортируем слайсы
				slices.SortFunc(expectedTasks, func(a, b models.Task) int {
					return a.ID - b.ID
				})
				slices.SortFunc(responseTasks, func(a, b models.Task) int {
					return a.ID - b.ID
				})
				for i := range expectedTasks {
					s.Equal(expectedTasks[i].ID, responseTasks[i].ID)
					s.Equal(expectedTasks[i].Title, responseTasks[i].Title)
					s.Equal(expectedTasks[i].Description, responseTasks[i].Description)
					s.Equal(expectedTasks[i].Status, responseTasks[i].Status)
					s.False(responseTasks[i].CreatedAt.IsZero())
					s.False(responseTasks[i].UpdatedAt.IsZero())
				}
			},
		},
		{
			name:           "Success - empty tasks list",
			fixtureBefore:  func() []models.Task { return nil },
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expectedTasks []models.Task) {
				var responseTasks []models.Task
				err := json.NewDecoder(body).Decode(&responseTasks)
				s.NoError(err)
				s.Empty(responseTasks)
			},
		},
		{
			name:           "Failure - cancelled context",
			fixtureBefore:  func() []models.Task { return nil },
			expectedStatus: http.StatusRequestTimeout,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expectedTasks []models.Task) {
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
			expectedTasks := tt.fixtureBefore()
			ctx := context.Background()
			if tt.cancelContext {
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			}
			url := fmt.Sprintf("%s/tasks", fixture.ApiV1RootPathFixture())
			request := httptest.NewRequest("GET", url, nil).WithContext(ctx)
			responseWriter := httptest.NewRecorder()
			s.handler.GetAllTasks(responseWriter, request)

			s.Equal(tt.expectedStatus, responseWriter.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(s.T(), responseWriter.Body, expectedTasks)
			}
		})
	}
}

// TestPostCreateTask - тестирует ручки POST .../tasks для создания новой задачи
func (s *TaskApiTestSuite) TestPostCreateTask() {
	tests := []struct {
		name           string
		requestBody    interface{}
		fixtureSetup   func()
		expectedStatus int
		checkResponse  func(t *testing.T, body *bytes.Buffer)
		cancelContext  bool
	}{
		{
			name:           "Success - create task",
			requestBody:    fixture.TaskForCreate(),
			fixtureSetup:   func() {},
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
			name:           "Failure - invalid JSON",
			requestBody:    "invalid json string", // невалидный JSON
			fixtureSetup:   func() {},
			expectedStatus: http.StatusUnprocessableEntity,
			checkResponse: func(t *testing.T, body *bytes.Buffer) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "invalid json")
			},
		},
		{
			name:           "Failure - validation error",
			requestBody:    map[string]string{"title": ""},
			fixtureSetup:   func() {},
			expectedStatus: http.StatusUnprocessableEntity,
			checkResponse: func(t *testing.T, body *bytes.Buffer) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "validation error in the header (3 to 100 characters allowed)")
			},
		},
		{
			name:           "Failure - cancelled context",
			requestBody:    fixture.TaskForCreate(),
			fixtureSetup:   func() {},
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
			tt.fixtureSetup()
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
			url := fmt.Sprintf("%s/tasks", fixture.ApiV1RootPathFixture())
			request := httptest.NewRequest("POST", url, bodyReader).WithContext(ctx)
			responseWriter := httptest.NewRecorder()
			s.handler.CreateTask(responseWriter, request)

			s.Equal(tt.expectedStatus, responseWriter.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(s.T(), responseWriter.Body)
			}
		})
	}
}

// TestGetTaskByID - тестирует ручки GET .../tasks/{id} для получения задачи по ID
func (s *TaskApiTestSuite) TestGetTaskByID() {
	tests := []struct {
		name           string
		requestID      string
		fixtureSetup   func() interface{}
		expectedStatus int
		checkResponse  func(t *testing.T, body *bytes.Buffer, expectedTask models.Task)
		cancelContext  bool
	}{
		{
			name: "Success - get task by id",
			fixtureSetup: func() interface{} {
				tasks, err := fixture.CreateManyTasks(s.dataBase, fixture.ManyTasksForCreate())
				s.NoError(err)
				return tasks
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expectedTask models.Task) {
				var existsTask models.Task
				err := json.NewDecoder(body).Decode(&existsTask)
				s.NoError(err)
				s.Equal(expectedTask.ID, existsTask.ID)
				s.Equal(expectedTask.Title, existsTask.Title)
				s.Equal(expectedTask.Description, existsTask.Description)
				s.Equal(expectedTask.Status, existsTask.Status)
				s.False(existsTask.CreatedAt.IsZero())
				s.False(existsTask.UpdatedAt.IsZero())
			},
		},
		{
			name: "Failure - not found task by id",
			fixtureSetup: func() interface{} {
				return "999"
			},
			expectedStatus: http.StatusNotFound,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expectedTask models.Task) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "not found")
			},
		},
		{
			name: "Failure - invalid id task",
			fixtureSetup: func() interface{} {
				return "number-one"
			},
			expectedStatus: http.StatusUnprocessableEntity,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expectedTask models.Task) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "invalid id value")
			},
		},
		{
			name:           "Failure - cancelled context",
			fixtureSetup:   func() interface{} { return "1" },
			expectedStatus: http.StatusRequestTimeout,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expectedTask models.Task) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "cancelled")
			},
			cancelContext: true,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			var requestID string
			var expectedTask models.Task
			interfaceAny := tt.fixtureSetup()
			if interfaceAny != nil {
				switch value := interfaceAny.(type) {
				case []models.Task:
					expectedTask = value[0]
					requestID = fmt.Sprintf("%v", expectedTask.ID)
				case string:
					requestID = value
				}
			}
			ctx := context.Background()
			if tt.cancelContext {
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			}
			url := fmt.Sprintf("%s/tasks/%s", fixture.ApiV1RootPathFixture(), requestID)
			request := httptest.NewRequest("GET", url, nil).WithContext(ctx)
			request.SetPathValue("id", requestID)
			responseWriter := httptest.NewRecorder()
			s.handler.GetTaskByID(responseWriter, request)

			s.Equal(tt.expectedStatus, responseWriter.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(s.T(), responseWriter.Body, expectedTask)
			}
		})
	}
}

// TestPutTaskByID - тестирует ручки PUT .../tasks/{id} для изменения задачи по ID
func (s *TaskApiTestSuite) TestPutTaskByID() {
	tests := []struct {
		name           string
		requestBody    map[string]string
		fixtureSetup   func() interface{}
		expectedStatus int
		checkResponse  func(t *testing.T, body *bytes.Buffer, expectedTask models.Task, fixtureUpdate map[string]string)
		cancelContext  bool
	}{
		{
			name:        "Success - update title, description and status",
			requestBody: fixture.SuccessFullDataForUpdate(),
			fixtureSetup: func() interface{} {
				tasks, err := fixture.CreateManyTasks(s.dataBase, fixture.ManyTasksForCreate())
				s.NoError(err)
				return tasks
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expectedTask models.Task, fixtureUpdate map[string]string) {
				var existsTask models.Task
				err := json.NewDecoder(body).Decode(&existsTask)
				s.NoError(err)
				s.Equal(expectedTask.ID, existsTask.ID)
				s.Equal(fixtureUpdate["title"], existsTask.Title)
				s.Equal(fixtureUpdate["description"], existsTask.Description)
				s.Equal(fixtureUpdate["status"], existsTask.Status.String())
			},
		},
		{
			name:        "Success - update only title",
			requestBody: fixture.SuccessTitleDataForUpdate(),
			fixtureSetup: func() interface{} {
				tasks, err := fixture.CreateManyTasks(s.dataBase, fixture.ManyTasksForCreate())
				s.NoError(err)
				return tasks
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expectedTask models.Task, fixtureUpdate map[string]string) {
				var existsTask models.Task
				err := json.NewDecoder(body).Decode(&existsTask)
				s.NoError(err)
				s.Equal(expectedTask.ID, existsTask.ID)
				s.Equal(fixtureUpdate["title"], existsTask.Title)
				s.Equal(expectedTask.Description, existsTask.Description)
				s.Equal(expectedTask.Status.String(), existsTask.Status.String())
			},
		},
		{
			name:        "Success - update only status",
			requestBody: fixture.SuccessStatusDataForUpdate(),
			fixtureSetup: func() interface{} {
				tasks, err := fixture.CreateManyTasks(s.dataBase, fixture.ManyTasksForCreate())
				s.NoError(err)
				return tasks
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expectedTask models.Task, fixtureUpdate map[string]string) {
				var existsTask models.Task
				err := json.NewDecoder(body).Decode(&existsTask)
				s.NoError(err)
				s.Equal(expectedTask.ID, existsTask.ID)
				s.Equal(fixtureUpdate["status"], existsTask.Status.String())
				s.Equal(expectedTask.Title, existsTask.Title)
				s.Equal(expectedTask.Description, existsTask.Description)
			},
		},
		{
			name: "Failure - not found task by id",
			fixtureSetup: func() interface{} {
				return "1"
			},
			expectedStatus: http.StatusNotFound,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expectedTask models.Task, fixtureUpdate map[string]string) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "not found")
			},
		},
		{
			name:        "Failure - not correct title",
			requestBody: fixture.ErrorTitleDataForUpdate(),
			fixtureSetup: func() interface{} {
				tasks, err := fixture.CreateManyTasks(s.dataBase, fixture.ManyTasksForCreate())
				s.NoError(err)
				return tasks
			},
			expectedStatus: http.StatusUnprocessableEntity,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expectedTask models.Task, fixtureUpdate map[string]string) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "validation error")
			},
		},
		{
			name:        "Failure - not correct status",
			requestBody: fixture.ErrorStatusDataForUpdate(),
			fixtureSetup: func() interface{} {
				tasks, err := fixture.CreateManyTasks(s.dataBase, fixture.ManyTasksForCreate())
				s.NoError(err)
				return tasks
			},
			expectedStatus: http.StatusUnprocessableEntity,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expectedTask models.Task, fixtureUpdate map[string]string) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "validation error")
			},
		},
		{
			name: "Failure - invalid id task",
			fixtureSetup: func() interface{} {
				return "number-one"
			},
			expectedStatus: http.StatusUnprocessableEntity,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expectedTask models.Task, fixtureUpdate map[string]string) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "invalid id value")
			},
		},
		{
			name:           "Failure - cancelled context",
			fixtureSetup:   func() interface{} { return "999" },
			expectedStatus: http.StatusRequestTimeout,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expectedTask models.Task, fixtureUpdate map[string]string) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "cancelled")
			},
			cancelContext: true,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			value := tt.fixtureSetup()
			var expectedTask models.Task
			var requestID string
			switch v := value.(type) {
			case []models.Task:
				expectedTask = v[0]
				requestID = fmt.Sprintf("%v", v[0].ID)
			case string:
				requestID = v
			}
			var bodyReader *bytes.Reader
			jsonData, _ := json.Marshal(tt.requestBody)
			bodyReader = bytes.NewReader(jsonData)
			ctx := context.Background()
			if tt.cancelContext {
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			}
			url := fmt.Sprintf("%s/tasks/%s", fixture.ApiV1RootPathFixture(), requestID)
			request := httptest.NewRequest("GET", url, bodyReader).WithContext(ctx)
			request.SetPathValue("id", requestID)
			responseWriter := httptest.NewRecorder()
			s.handler.UpdateTaskByID(responseWriter, request)

			s.Equal(tt.expectedStatus, responseWriter.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(s.T(), responseWriter.Body, expectedTask, tt.requestBody)
			}
		})
	}
}

// TestDeleteTaskByID - тестирует ручки DELETE .../tasks/{id} для удаления задачи по ID
func (s *TaskApiTestSuite) TestDeleteTaskByID() {
	tests := []struct {
		name           string
		requestID      string
		fixtureSetup   func() *models.Task
		expectedStatus int
		checkResponse  func(t *testing.T, body *bytes.Buffer)
		cancelContext  bool
	}{
		{
			name:      "Success - delete task by id",
			requestID: "1",
			fixtureSetup: func() *models.Task {
				tasks, err := fixture.CreateManyTasks(s.dataBase, fixture.ManyTasksForCreate())
				s.NoError(err)
				return &tasks[0]
			},
			expectedStatus: http.StatusNoContent,
			checkResponse: func(t *testing.T, body *bytes.Buffer) {
				// у 204 No Content тело должно быть пустым
				s.Empty(body.String())
			},
		},
		{
			name:      "Failure - task not found",
			requestID: "999",
			fixtureSetup: func() *models.Task {
				return nil
			},
			expectedStatus: http.StatusNotFound,
			checkResponse: func(t *testing.T, body *bytes.Buffer) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "not found")
			},
		},
		{
			name:           "Failure - invalid id",
			requestID:      "invalid-id",
			fixtureSetup:   func() *models.Task { return nil },
			expectedStatus: http.StatusUnprocessableEntity,
			checkResponse: func(t *testing.T, body *bytes.Buffer) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "invalid id value")
			},
		},
		{
			name:           "Failure - cancelled context",
			requestID:      "1",
			fixtureSetup:   func() *models.Task { return nil },
			expectedStatus: http.StatusRequestTimeout,
			checkResponse: func(t *testing.T, body *bytes.Buffer) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "cancelled")
			},
			cancelContext: true,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			tt.fixtureSetup()

			ctx := context.Background()
			if tt.cancelContext {
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			}

			url := fmt.Sprintf("%s/tasks/%s", fixture.ApiV1RootPathFixture(), tt.requestID)
			request := httptest.NewRequest("DELETE", url, nil).WithContext(ctx)
			request.SetPathValue("id", tt.requestID)
			responseWriter := httptest.NewRecorder()

			s.handler.DeleteTaskByID(responseWriter, request)

			s.Equal(tt.expectedStatus, responseWriter.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(s.T(), responseWriter.Body)
			}
		})
	}
}

// TestGetTaskByStatus - тестирует ручки GET .../tasks/status/{status} для получения задач по статусу
func (s *TaskApiTestSuite) TestGetTaskByStatus() {
	tests := []struct {
		name           string
		statusParam    string // статус для URL
		fixtureSetup   func() []models.Task
		expectedStatus int
		checkResponse  func(t *testing.T, body *bytes.Buffer, expected []models.Task)
		cancelContext  bool
	}{
		{
			name:        "Success - get tasks by pending status",
			statusParam: "pending",
			fixtureSetup: func() []models.Task {
				tasks, err := fixture.CreateManyTasks(s.dataBase, fixture.ManyTasksForCreate())
				s.NoError(err)
				return tasks
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expected []models.Task) {
				var responseTasks []models.Task
				err := json.NewDecoder(body).Decode(&responseTasks)
				s.NoError(err)
				for _, task := range responseTasks {
					s.Equal(models.StatusPending, task.Status)
				}
				s.Len(responseTasks, len(expected))
				// сортируем слайсы
				slices.SortFunc(expected, func(a, b models.Task) int {
					return a.ID - b.ID
				})
				slices.SortFunc(responseTasks, func(a, b models.Task) int {
					return a.ID - b.ID
				})
				for i := range expected {
					s.Equal(expected[i].ID, responseTasks[i].ID)
					s.Equal(expected[i].Title, responseTasks[i].Title)
					s.Equal(expected[i].Description, responseTasks[i].Description)
					s.False(responseTasks[i].CreatedAt.IsZero())
				}
			},
		},
		{
			name:        "Success - get tasks by completed status",
			statusParam: "completed",
			fixtureSetup: func() []models.Task {
				return []models.Task{} // пустой список по статусу
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expected []models.Task) {
				var responseTasks []models.Task
				err := json.NewDecoder(body).Decode(&responseTasks)
				s.NoError(err)
				s.Empty(responseTasks)
			},
		},
		{
			name:        "Failure - invalid status",
			statusParam: "invalid-status",
			fixtureSetup: func() []models.Task {
				return nil
			},
			expectedStatus: http.StatusUnprocessableEntity,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expected []models.Task) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "validation error")
			},
		},
		{
			name:        "Failure - cancelled context",
			statusParam: "pending",
			fixtureSetup: func() []models.Task {
				return nil
			},
			expectedStatus: http.StatusRequestTimeout,
			checkResponse: func(t *testing.T, body *bytes.Buffer, expected []models.Task) {
				var errorResp utils.ErrorResponse
				err := json.NewDecoder(body).Decode(&errorResp)
				s.NoError(err)
				s.Contains(strings.ToLower(errorResp.Message), "cancelled")
			},
			cancelContext: true,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			expectedTasks := tt.fixtureSetup()

			ctx := context.Background()
			if tt.cancelContext {
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			}

			url := fmt.Sprintf("%s/tasks/status/%s", fixture.ApiV1RootPathFixture(), tt.statusParam)
			request := httptest.NewRequest("GET", url, nil).WithContext(ctx)
			request.SetPathValue("status", tt.statusParam)
			responseWriter := httptest.NewRecorder()

			s.handler.GetTaskByStatus(responseWriter, request)

			s.Equal(tt.expectedStatus, responseWriter.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(s.T(), responseWriter.Body, expectedTasks)
			}
		})
	}
}

// TestTaskHandlerSuite - обертка для запуска набора тестов
func TestTaskHandlerSuite(t *testing.T) {
	suite.Run(t, new(TaskApiTestSuite))
}
