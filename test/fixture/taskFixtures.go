package fixture

import (
	"fmt"

	"github.com/stelmakhdigital/todo_api/internal/models"
	"github.com/stelmakhdigital/todo_api/internal/repository/memory"
)

func ManyTasksFixturesForGetAll() []models.Task {
	return []models.Task{
		{ID: 1, Title: "Task 1", Description: "TEST", Status: models.StatusPending},
		{ID: 2, Title: "Task 2", Description: "TEST", Status: models.StatusCompleted},
		{ID: 3, Title: "Task 3", Description: "TEST", Status: models.StatusProgress},
	}
}

func CreatedTaskFixture() *models.Task {
	return &models.Task{ID: 1, Title: "Task 1", Description: "TEST", Status: models.StatusPending}
}

func TaskForCreate() *models.RequestCreateTask {
	return &models.RequestCreateTask{Title: "Task 1", Description: "TEST"}
}

func ErrorTaskForCreate() *models.RequestCreateTask {
	return &models.RequestCreateTask{Title: ""}
}

func ManyTasksForCreate() []models.RequestCreateTask {
	return []models.RequestCreateTask{
		{Title: "Task 1", Description: "TEST 1"},
		{Title: "Task 2", Description: "TEST 2"},
		{Title: "Task 3", Description: "TEST 3"},
	}
}

func CreateManyTasks(db memory.DataBase, tasks []models.RequestCreateTask) ([]models.Task, error) {
	var createdTasks []models.Task
	for _, task := range tasks {
		newTask, err := db.Create(task)
		if err != nil {
			return nil, fmt.Errorf("%s", err.Error())
		}
		createdTasks = append(createdTasks, *newTask)
	}
	return createdTasks, nil
}

func ErrorTitleDataForUpdate() map[string]string {
	return map[string]string{
		"title": "",
	}
}

func ErrorStatusDataForUpdate() map[string]string {
	return map[string]string{
		"status": "wrong",
	}
}

func SuccessFullDataForUpdate() map[string]string {
	return map[string]string{
		"title":       "success update title",
		"description": "success update description",
		"status":      models.StatusCompleted.String(),
	}
}

func SuccessTitleDataForUpdate() map[string]string {
	return map[string]string{
		"title": "success update title",
	}
}

func SuccessStatusDataForUpdate() map[string]string {
	return map[string]string{
		"status": models.StatusProgress.String(),
	}
}
