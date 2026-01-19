package repository

import (
	"context"
	"strings"

	"github.com/stelmakhdigital/todo_api/internal/models"
	"github.com/stelmakhdigital/todo_api/internal/repository/memory"
)

type Storage interface {
	GetAll(ctx context.Context) []models.Task
	GetByID(ctx context.Context, id int) (*models.Task, error)
	GetByStatus(ctx context.Context, status string) ([]models.Task, error)
	Create(ctx context.Context, task models.RequestCreateTask) (*models.Task, error)
	Update(ctx context.Context, id int, task models.RequestUpdateTask) (*models.Task, error)
	Delete(ctx context.Context, id int) error
}

type storage struct {
	dBase memory.DataBase
}

func NewStorage(base memory.DataBase) Storage {
	return &storage{dBase: base}
}

func (s *storage) GetAll(ctx context.Context) []models.Task {
	// Проверка контекста перед операцией
	if ctx.Err() != nil {
		return []models.Task{}
	}
	return s.dBase.GetAll()
}

func (s *storage) GetByID(ctx context.Context, id int) (*models.Task, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return s.dBase.Get(id)
}

func (s *storage) Create(ctx context.Context, task models.RequestCreateTask) (*models.Task, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return s.dBase.Create(task)
}

func (s *storage) Update(ctx context.Context, id int, task models.RequestUpdateTask) (*models.Task, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return s.dBase.Edit(id, task)
}

func (s *storage) Delete(ctx context.Context, id int) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return s.dBase.Delete(id)
}

func (s *storage) GetByStatus(ctx context.Context, status string) ([]models.Task, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	tasks := s.dBase.GetAll()
	filteredTasks := make([]models.Task, 0)

	for _, task := range tasks {
		if strings.Contains(task.Status.String(), status) {
			filteredTasks = append(filteredTasks, task)
		}
	}
	return filteredTasks, nil
}
