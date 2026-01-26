package service

import (
	"context"

	"github.com/stelmakhdigital/todo_api/internal/models"
	"github.com/stelmakhdigital/todo_api/internal/repository"
)

type TaskService interface {
	List(ctx context.Context) ([]models.Task, error)
	Create(ctx context.Context, dataTask models.RequestCreateTask) (*models.Task, error)
	Delete(ctx context.Context, id int) error
	Get(ctx context.Context, id int) (*models.Task, error)
	GetByStatus(ctx context.Context, status string) ([]models.Task, error)
	Update(ctx context.Context, id int, dataTask models.RequestUpdateTask) (*models.Task, error)
}

type taskService struct {
	repo repository.Storage
}

func NewTaskService(repo repository.Storage) TaskService {
	return &taskService{repo: repo}
}

func (s *taskService) List(ctx context.Context) ([]models.Task, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return s.repo.GetAll(ctx), nil
}

func (s *taskService) Create(ctx context.Context, dataTask models.RequestCreateTask) (*models.Task, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	err := models.ValidateTask(&dataTask.Title, &dataTask.Description, nil)
	if err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, dataTask)
}

func (s *taskService) Delete(ctx context.Context, id int) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return s.repo.Delete(ctx, id)
}

func (s *taskService) Get(ctx context.Context, id int) (*models.Task, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return s.repo.GetByID(ctx, id)
}

func (s *taskService) Update(ctx context.Context, id int, dataTask models.RequestUpdateTask) (*models.Task, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	err := models.ValidateTask(dataTask.Title, dataTask.Description, (*string)(dataTask.Status))
	if err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, dataTask)
}

func (s *taskService) GetByStatus(ctx context.Context, status string) ([]models.Task, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	err := models.ValidateTask(nil, nil, &status)
	if err != nil {
		return nil, err
	}
	return s.repo.GetByStatus(ctx, status)
}
