package fixture

import "github.com/stelmakhdigital/todo_api/internal/models"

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

func TaskFixtureForCreate() *models.RequestCreateTask {
	return &models.RequestCreateTask{Title: "Task 1", Description: "TEST"}
}

func ErrorTaskFixtureForCreate() *models.RequestCreateTask {
	return &models.RequestCreateTask{Title: ""}
}
