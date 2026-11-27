package taskmanager_test

import (
	"errors"
	"testing"

	"taskmanager"
)

type taskTestCase struct {
	name        string
	id          int
	title       string
	description string

	expectedTitle  string
	expectedStatus taskmanager.Status

	expectedErr error
}

func TestNewTask(t *testing.T) {
	tests := []taskTestCase{
		{
			name: "Negative ID",

			id:          -1,
			title:       "негативный id",
			description: "описание ееее",

			expectedErr: taskmanager.ErrInvalidID,
		},
		{
			name: "Empty title",

			id:          1,
			title:       "",
			description: "пустное название",

			expectedErr: taskmanager.ErrInvalidTitle,
		},
		{
			name: "Correct task",

			id:          2,
			title:       "корректная задача",
			description: "описание ееее",

			expectedStatus: taskmanager.StatusPending,
		},
		{
			name: "Trim spaces",

			id:          4,
			title:       "   корректная задача   ",
			description: "описание ееее",

			expectedTitle:  "корректная задача",
			expectedStatus: taskmanager.StatusPending,
		},
		{
			name: "Only spaces in title",

			id:          3,
			title:       "                ",
			description: "название из пробелов",

			expectedErr: taskmanager.ErrInvalidTitle,
		},
		{
			name: "Zero ID",

			id:          0,
			title:       "нулевой id",
			description: "описание ееее",

			expectedErr: taskmanager.ErrInvalidID,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			task, err := taskmanager.NewTask(test.id, test.title, test.description)
			// если мы ожидаем какую то ошибку - то нужно её проверить
			if test.expectedErr != nil {
				checkError(t, test.expectedErr, err)

				if task != nil {
					t.Error("expected nil task when error occurs")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if task == nil {
				t.Fatal("expected task, got nil")
			}

			if task.ID != test.id {
				t.Errorf("invalid id, want=`%d`, got=`%d`", test.id, task.ID)
			}

			if task.Title != test.expectedTitle {
				t.Errorf("invalid title, want=`%q`, got=`%q`", test.expectedTitle, task.Title)
			}

			if task.Description != test.description {
				t.Errorf("invalid description, want=`%q`, got=`%q`", test.description, task.Description)
			}

			if task.Status != test.expectedStatus {
				t.Errorf("invalid status, want=`%q`, got=`%q`", test.expectedStatus, task.Status)
			}

			if task.CreatedAt.IsZero() {
				t.Error("CreatedAt should not be zero")
			}

			if !task.CreatedAt.Equal(task.UpdatedAt) {
				t.Errorf("CreatedAt and UpdatedAt should be equal, CreatedAt=`%v`, UpdatedAt=`%v`", task.CreatedAt, task.UpdatedAt)
			}
		})

	}
}

func TestUpdateTitle(t *testing.T) {
	tests := []taskTestCase{
		{
			name:        "Empty string",
			title:       "",
			expectedErr: taskmanager.ErrInvalidTitle,
		},
		{
			name:        "Only spaces in title",
			title:       "                  ",
			expectedErr: taskmanager.ErrInvalidTitle,
		},
		{
			name:          "Trim spaces",
			title:         "  Ya ya  ya    ",
			expectedTitle: "Ya ya  ya",
		},
		{
			name:          "Correct new title",
			title:         "Yayaya",
			expectedTitle: "Yayaya",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			task, err := taskmanager.NewTask(1, "Название", "Описание")
			if err != nil {
				t.Fatalf("failed to create new task: %v", err)
			}
			oldTitle := task.Title
			oldUpdatedAt := task.UpdatedAt

			err = task.UpdateTitle(test.title)

			if test.expectedErr != nil {
				checkError(t, test.expectedErr, err)

				if task.Title != oldTitle {
					t.Errorf("Title was edited but method UpdateTitle returned error, old title=`%q`, edited=`%q`", oldTitle, task.Title)
				}

				if !task.UpdatedAt.Equal(oldUpdatedAt) {
					t.Errorf("UpdatedAt was edited but method UpdateTitle returned error, old UpdatedAt=`%q`, edited=`%q`", oldUpdatedAt, task.UpdatedAt)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if task.Title != test.expectedTitle {
				t.Errorf("unexpected title, want=`%q`, got=`%q`", test.expectedTitle, task.Title)
			}

			if !task.UpdatedAt.After(oldUpdatedAt) {
				t.Error("unexpected `UpdateAt` time")
			}
		})
	}
}

// func (t *Task) UpdateStatus(status Status) error {
// 	switch status {
// 	case StatusPending, StatusInProgress, StatusCompleted:
// 		t.Status = status
// 		t.UpdatedAt = time.Now()
// 		return nil
// 	default:
// 		return ErrInvalidStatus
// 	}
// }

func TestUpdateStatus(t *testing.T)

func checkError(t *testing.T, want, got error) {
	t.Helper()

	if !errors.Is(got, want) {
		t.Errorf("unexpected error: want - `%v`, got - `%v`", want, got)
	}
}
