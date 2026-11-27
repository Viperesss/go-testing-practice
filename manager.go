package taskmanager

import (
	"errors"
	"sort"
	"strings"
	"sync"
)

type Manager struct {
	mu    sync.RWMutex
	tasks map[int]*Task
}

func NewManager() *Manager {
	return &Manager{
		tasks: make(map[int]*Task),
	}
}

func (m *Manager) Create(title, description string) (*Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	id := len(m.tasks) + 1

	task, err := NewTask(id, title, description)
	if err != nil {
		return nil, err
	}

	m.tasks[id] = task

	return task, nil
}

func (m *Manager) Get(id int) (*Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if id <= 0 {
		return nil, ErrInvalidID
	}

	task, exists := m.tasks[id]
	if !exists {
		return nil, ErrTaskNotFound
	}

	return task, nil
}

func (m *Manager) Delete(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if id <= 0 {
		return ErrInvalidID
	}

	if _, exists := m.tasks[id]; !exists {
		return ErrTaskNotFound
	}

	delete(m.tasks, id)

	return nil
}

func (m *Manager) List() []*Task {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*Task, 0, len(m.tasks))

	for _, task := range m.tasks {
		result = append(result, task)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}

func (m *Manager) Search(query string) []*Task {
	m.mu.RLock()
	defer m.mu.RUnlock()

	query = strings.ToLower(strings.TrimSpace(query))

	var result []*Task

	for _, task := range m.tasks {
		title := strings.ToLower(task.Title)
		description := strings.ToLower(task.Description)

		if strings.Contains(title, query) ||
			strings.Contains(description, query) {
			result = append(result, task)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}

func (m *Manager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.tasks)
}

func (m *Manager) Complete(id int) error {
	task, err := m.Get(id)
	if err != nil {
		return err
	}

	return task.UpdateStatus(StatusCompleted)
}

func (m *Manager) UpdateTitle(id int, title string) error {
	task, err := m.Get(id)
	if err != nil {
		return err
	}

	return task.UpdateTitle(title)
}

func (m *Manager) UpdateStatus(id int, status Status) error {
	task, err := m.Get(id)
	if err != nil {
		return err
	}

	return task.UpdateStatus(status)
}

var _ = errors.Is
