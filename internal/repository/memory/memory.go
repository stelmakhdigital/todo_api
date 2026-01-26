package memory

import (
	"sync"

	"github.com/stelmakhdigital/todo_api/internal/models"
	"github.com/stelmakhdigital/todo_api/internal/utils"
)

type DataBase interface {
	Create(task models.RequestCreateTask) (*models.Task, error)
	Edit(id int, task models.RequestUpdateTask) (*models.Task, error)
	Get(id int) (*models.Task, error)
	GetAll() []models.Task
	Delete(id int) error
}

type memoryDB struct {
	tasks  map[int]models.Task
	mu     sync.RWMutex
	nextID int
}

func NewDataBase() DataBase {
	return &memoryDB{
		tasks:  make(map[int]models.Task),
		nextID: 1,
	}
}

func (db *memoryDB) Create(task models.RequestCreateTask) (*models.Task, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	newTask, err := models.NewTask(db.nextID, task.Title, task.Description, models.StatusPending.String())
	if err != nil {
		return nil, err
	}
	db.tasks[db.nextID] = *newTask
	db.nextID++
	return newTask, nil
}

func (db *memoryDB) GetAll() []models.Task {
	db.mu.RLock()
	defer db.mu.RUnlock()

	tasks := make([]models.Task, 0, len(db.tasks))
	for _, task := range db.tasks {
		tasks = append(tasks, task)
	}
	return tasks
}

func (db *memoryDB) Get(id int) (*models.Task, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	task, exists := db.tasks[id]
	if !exists {
		return nil, models.ErrTaskNotFound
	}
	return &task, nil
}

func (db *memoryDB) Edit(id int, dataTask models.RequestUpdateTask) (*models.Task, error) {
	db.mu.Lock()
	defer db.mu.Unlock()

	task, exists := db.tasks[id]

	if !exists {
		return nil, models.ErrTaskNotFound
	}

	if dataTask.Title != nil {
		task.Title = *dataTask.Title
	}
	if dataTask.Description != nil {
		task.Description = *dataTask.Description
	}
	if dataTask.Status != nil {
		task.Status = *dataTask.Status
	}
	task.UpdatedAt = utils.DateTimeWithoutMonotonicClock()

	db.tasks[id] = task
	return &task, nil
}

func (db *memoryDB) Delete(id int) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.tasks[id]; !exists {
		return models.ErrTaskNotFound
	}

	delete(db.tasks, id)
	return nil
}
