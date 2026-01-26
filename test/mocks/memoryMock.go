package mocks

import (
	"github.com/stelmakhdigital/todo_api/internal/models"
	"github.com/stretchr/testify/mock"
)

type MockMemmory struct {
	mock.Mock
}

func (m *MockMemmory) Create(task models.RequestCreateTask) (*models.Task, error) {
	args := m.Called(task)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Task), args.Error(1)
}

func (m *MockMemmory) Edit(id int, task models.RequestUpdateTask) (*models.Task, error) {
	args := m.Called(id, task)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Task), args.Error(1)
}

func (m *MockMemmory) Get(id int) (*models.Task, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Task), args.Error(1)
}

func (m *MockMemmory) GetAll() []models.Task {
	args := m.Called()
	return args.Get(0).([]models.Task)
}

func (m *MockMemmory) Delete(id int) error {
	args := m.Called(id)
	return args.Error(1)
}
