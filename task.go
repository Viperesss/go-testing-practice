package taskmanager

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrTaskNotFound  = errors.New("task not found")
	ErrInvalidTitle  = errors.New("invalid task title")
	ErrInvalidID     = errors.New("invalid task id")
	ErrInvalidStatus = errors.New("invalid task status")
)

type Status string

const (
	StatusPending    Status = "pending"
	StatusInProgress Status = "in_progress"
	StatusCompleted  Status = "completed"
)

type Task struct {
	ID          int
	Title       string
	Description string
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewTask(id int, title, description string) (*Task, error) {
	if id <= 0 {
		return nil, ErrInvalidID
	}

	title = strings.TrimSpace(title)

	if title == "" {
		return nil, ErrInvalidTitle
	}

	now := time.Now()

	return &Task{
		ID:          id,
		Title:       title,
		Description: description,
		Status:      StatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func (t *Task) UpdateTitle(title string) error {
	title = strings.TrimSpace(title)

	if title == "" {
		return ErrInvalidTitle
	}

	t.Title = title
	t.UpdatedAt = time.Now()

	return nil
}

func (t *Task) UpdateStatus(status Status) error {
	switch status {
	case StatusPending, StatusInProgress, StatusCompleted:
		t.Status = status
		t.UpdatedAt = time.Now()
		return nil
	default:
		return ErrInvalidStatus
	}
}

func (t *Task) IsCompleted() bool {
	return t.Status == StatusCompleted
}
