package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/stelmakhdigital/todo_api/configs/environment"
	"github.com/stelmakhdigital/todo_api/configs/logger/console"
	"github.com/stelmakhdigital/todo_api/internal/models"
	"github.com/stelmakhdigital/todo_api/internal/service"
	"github.com/stelmakhdigital/todo_api/internal/utils"
)

type TaskHandler struct {
	srv service.TaskService
}

func NewTaskHandler(srv service.TaskService) *TaskHandler {
	return &TaskHandler{srv: srv}
}

func (h *TaskHandler) RegisterRoutes(mux *http.ServeMux, rootPath string) {
	VersionRoute(mux, "GET", rootPath, "/"+environment.AppConfigs.Api.Version, "/tasks", h.GetAllTasks)
	VersionRoute(mux, "POST", rootPath, "/"+environment.AppConfigs.Api.Version, "/tasks", h.CreateTask)
	VersionRoute(mux, "GET", rootPath, "/"+environment.AppConfigs.Api.Version, "/tasks/{id}", h.GetTaskByID)
	VersionRoute(mux, "DELETE", rootPath, "/"+environment.AppConfigs.Api.Version, "/tasks/{id}", h.DeleteTaskByID)
	VersionRoute(mux, "PUT", rootPath, "/"+environment.AppConfigs.Api.Version, "/tasks/{id}", h.UpdateTaskByID)
	VersionRoute(mux, "GET", rootPath, "/"+environment.AppConfigs.Api.Version, "/tasks/status/{status}", h.GetTaskByStatus)
}

// @Summary Список задач
// @Description Получить все задачи или создать новую
// @Tags Tasks
// @Produce json
// @Success 200 {object} []models.Task "Список задач"
// @Failure 404 {string} string "Not Found"
// @Router /api/v1/tasks [get]
func (h *TaskHandler) GetAllTasks(w http.ResponseWriter, r *http.Request) {
	// Проверка контекста перед выполнением
	if r.Context().Err() != nil {
		utils.ErrorResponseJSON(w, "Request Cancelled", http.StatusRequestTimeout)
		return
	}

	task, err := h.srv.List(r.Context())
	if err != nil {
		console.Log.Error(fmt.Errorf("(tasks)(DeleteTaskByID)(List): \n %w", err))
		utils.ErrorResponseJSON(w, err, http.StatusBadRequest)
		return
	}
	utils.ResponseJSON(w, task, http.StatusOK)
}

// @Summary Создать задачу
// @Description Создать новую задачу
// @Tags Tasks
// @Accept json
// @Param task body models.RequestCreateTask true "Данные по задаче"
// @Success 201 {object} models.Task "Созданная задача"
// @Failure 400 {string} string "Bad Request"
// @Failure 422 {string} string "Unprocessable Entity"
// @Router /api/v1/tasks [post]
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	if r.Context().Err() != nil {
		utils.ErrorResponseJSON(w, "Request Cancelled", http.StatusRequestTimeout)
		return
	}
	var taskData models.RequestCreateTask
	if err := json.NewDecoder(r.Body).Decode(&taskData); err != nil {
		utils.ErrorResponseJSON(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	err := models.ValidateTask(&taskData.Title, &taskData.Description, nil)
	if err != nil {
		utils.ErrorResponseJSON(w, err, http.StatusUnprocessableEntity)
		return
	}
	createdTask, err := h.srv.Create(r.Context(), taskData)
	if err != nil {
		console.Log.Error(fmt.Errorf("(tasks)(DeleteTaskByID)(Create): \n %w", err))
		utils.ErrorResponseJSON(w, err, http.StatusBadRequest)
		return
	}
	utils.ResponseJSON(w, createdTask, http.StatusCreated)
}

// @Summary Получить задачу по ID
// @Description Получить определенную задачу по переданному ID
// @Tags Tasks
// @Produce json
// @Param id path int true "ID задачи"
// @Success 200 {object} models.Task "Задача"
// @Failure 400 {string} string "Bad Request"
// @Failure 404 {string} string "Not Found"
// @Router /api/v1/tasks/{id} [get]
func (h *TaskHandler) GetTaskByID(w http.ResponseWriter, r *http.Request) {
	// Проверка контекста перед выполнением
	if r.Context().Err() != nil {
		utils.ErrorResponseJSON(w, "Request Cancelled", http.StatusRequestTimeout)
		return
	}
	taskID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.ErrorResponseJSON(w, "Не корректное значение ID", http.StatusBadRequest)
		return
	}
	task, err := h.srv.Get(r.Context(), taskID)
	if err != nil {
		console.Log.Error(fmt.Errorf("(tasks)(DeleteTaskByID)(Get): \n %w", err))
		utils.ErrorResponseJSON(w, err, http.StatusNotFound)
		return
	}
	utils.ResponseJSON(w, task, http.StatusOK)
}

// @Summary Удалить задачу по ID
// @Description Удаление определенной задачи по переданному ID
// @Tags Tasks
// @Produce json
// @Param id path int true "ID задачи"
// @Success 204 {string} string "No Content"
// @Failure 400 {string} string "Bad Request"
// @Failure 404 {string} string "Not Found"
// @Router /api/v1/tasks/{id} [delete]
func (h *TaskHandler) DeleteTaskByID(w http.ResponseWriter, r *http.Request) {
	if r.Context().Err() != nil {
		utils.ErrorResponseJSON(w, "Request Cancelled", http.StatusRequestTimeout)
		return
	}
	taskID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.ErrorResponseJSON(w, "Не корректное значение ID", http.StatusBadRequest)
		return
	}
	err = h.srv.Delete(r.Context(), taskID)
	if err != nil {
		console.Log.Error(fmt.Errorf("(tasks)(DeleteTaskByID)(Delete): \n %w", err))
		utils.ErrorResponseJSON(w, err, http.StatusBadRequest)
		return
	}
	utils.ResponseStatus(w, http.StatusNoContent)
}

// @Summary Обновить задачу по ID
// @Description Обновление определенной задачи по переданному ID. Cтатус может быть pending|in_progress|completed
// @Tags Tasks
// @Accept json
// @Produce json
// @Param id path int true "ID задачи"
// @Param task body models.RequestUpdateTask true "Данные по задаче"
// @Success 200 {object} models.Task "Обновленная Задача"
// @Failure 400 {string} string "Bad Request"
// @Failure 404 {string} string "Not Found"
// @Router /api/v1/tasks/{id} [put]
func (h *TaskHandler) UpdateTaskByID(w http.ResponseWriter, r *http.Request) {
	if r.Context().Err() != nil {
		utils.ErrorResponseJSON(w, "Request Cancelled", http.StatusRequestTimeout)
		return
	}
	taskID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.ErrorResponseJSON(w, "Не корректное значение ID", http.StatusBadRequest)
		return
	}
	var taskData models.RequestUpdateTask
	if err := json.NewDecoder(r.Body).Decode(&taskData); err != nil {
		console.Log.Error(fmt.Errorf("(tasks)(UpdateTaskByID)(NewDecoder): \n %w", err))
		utils.ErrorResponseJSON(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	updatedTask, err := h.srv.Update(r.Context(), taskID, taskData)
	if err != nil {
		console.Log.Error(fmt.Errorf("(tasks)(UpdateTaskByID)(Update): \n %w", err))
		utils.ErrorResponseJSON(w, err, http.StatusBadRequest)
		return
	}
	utils.ResponseJSON(w, updatedTask, http.StatusOK)
}

// @Summary Получить задачу по Status
// @Description Получить определенную задачу по переданному статусу
// @Tags Tasks
// @Produce json
// @Param status path string true "Статус задачи"
// @Success 200 {object} []models.Task "Список задач"
// @Failure 400 {string} string "Bad Request"
// @Failure 404 {string} string "Not Found"
// @Router /api/v1/tasks/status/{status} [get]
func (h *TaskHandler) GetTaskByStatus(w http.ResponseWriter, r *http.Request) {
	// Проверка контекста перед выполнением
	if r.Context().Err() != nil {
		utils.ErrorResponseJSON(w, "Request Cancelled", http.StatusRequestTimeout)
		return
	}
	tasks, err := h.srv.GetByStatus(r.Context(), r.PathValue("status"))
	if err != nil {
		console.Log.Error(fmt.Errorf("(tasks)(GetTasksByStatus)(GetByStatus): \n %w", err))
		utils.ErrorResponseJSON(w, err, http.StatusNotFound)
		return
	}
	utils.ResponseJSON(w, tasks, http.StatusOK)
}
