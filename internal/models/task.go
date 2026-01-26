package models

import (
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/stelmakhdigital/todo_api/internal/utils"
)

// type-alias
type Status string

var (
	ErrInvalidStatus   = errors.New("invalid status")
	ErrInvalidID       = errors.New("invalid ID")
	ErrTaskNotFound    = errors.New("issue not found")
	ErrTaskTitle       = errors.New("3 to 100 characters allowed")
	ErrTaskDescription = errors.New("up to 500 characters allowed")
)

const (
	StatusPending   Status = "pending"
	StatusProgress  Status = "in_progress"
	StatusCompleted Status = "completed"
)

type RequestCreateTask struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

type RequestUpdateTask struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Status      *Status `json:"status,omitempty"`
}

// теги структур json или yaml задаются через тильда кавычки
// omitempty - пропустить если нету значения
// "-" - исключить вообще
type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"created,omitempty"`
	UpdatedAt   time.Time `json:"updated,omitempty"`
}

// это метод - функция с получателем (receiver)
// реализует интерфейс для вывода значения с преобразованием типов
// fmt.PrintLn(StatusPending) вызовет StatusPending.String() и выведет "pending"
func (status Status) String() string {
	return string(status)
}

func (status Status) Valid() bool {
	switch status {
	case StatusPending, StatusProgress, StatusCompleted:
		return true
	}
	return false
}

// NewTask - конструктор указывается через New префикс. У конструктора нет именованных аргументов -
// аргументы должны передаваться в том же порядке
func NewTask(id int, title, description, status string) (*Task, error) {
	err := ValidateTask(&title, &description, &status)
	if err != nil {
		return nil, err
	}
	now := utils.DateTimeWithoutMonotonicClock()
	return &Task{
		ID:          id,
		Title:       title,
		Description: description,
		Status:      Status(status),
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// %w позволяет обернуть ошибку для error.Is() проверки
func ValidateTask(title, description, status *string) error {
	if status != nil {
		if !Status(*status).Valid() {
			return fmt.Errorf("validation error (%w): %s", ErrInvalidStatus, *status)
		}
	}
	if title != nil {
		// проверяем кол-во символов по Unicode через руны
		if utf8.RuneCountInString(*title) <= 3 || utf8.RuneCountInString(*title) > 100 {
			return fmt.Errorf("validation error in the header (%w)", ErrTaskTitle)
		}

	}
	if description != nil {
		if utf8.RuneCountInString(*description) > 500 {
			return fmt.Errorf("validation error in the task description (%w)", ErrTaskDescription)
		}
	}
	return nil
}
