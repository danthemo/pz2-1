package service

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	ErrValidation = errors.New("validation error")
	ErrNotFound   = errors.New("task not found")
)

type Task struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	DueDate     string `json:"due_date,omitempty"`
	Done        bool   `json:"done"`
}

type CreateTaskInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	DueDate     string `json:"due_date"`
}

type UpdateTaskInput struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	DueDate     *string `json:"due_date,omitempty"`
	Done        *bool   `json:"done,omitempty"`
}

type Store struct {
	mu     sync.RWMutex
	tasks  map[string]Task
	nextID int
}

func NewStore() *Store {
	return &Store{
		tasks:  make(map[string]Task),
		nextID: 1,
	}
}

func (s *Store) Create(input CreateTaskInput) (Task, error) {
	if err := validateTitle(input.Title); err != nil {
		return Task{}, err
	}

	if err := validateDueDate(input.DueDate); err != nil {
		return Task{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	task := Task{
		ID:          fmt.Sprintf("t_%03d", s.nextID),
		Title:       strings.TrimSpace(input.Title),
		Description: strings.TrimSpace(input.Description),
		DueDate:     strings.TrimSpace(input.DueDate),
		Done:        false,
	}

	s.tasks[task.ID] = task
	s.nextID++

	return task, nil
}

func (s *Store) List() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		result = append(result, task)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}

func (s *Store) Get(id string) (Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[id]
	if !ok {
		return Task{}, ErrNotFound
	}

	return task, nil
}

func (s *Store) Update(id string, input UpdateTaskInput) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[id]
	if !ok {
		return Task{}, ErrNotFound
	}

	if input.Title != nil {
		if err := validateTitle(*input.Title); err != nil {
			return Task{}, err
		}
		task.Title = strings.TrimSpace(*input.Title)
	}

	if input.Description != nil {
		task.Description = strings.TrimSpace(*input.Description)
	}

	if input.DueDate != nil {
		if err := validateDueDate(*input.DueDate); err != nil {
			return Task{}, err
		}
		task.DueDate = strings.TrimSpace(*input.DueDate)
	}

	if input.Done != nil {
		task.Done = *input.Done
	}

	s.tasks[id] = task

	return task, nil
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return ErrNotFound
	}

	delete(s.tasks, id)
	return nil
}

func validateTitle(title string) error {
	if strings.TrimSpace(title) == "" {
		return fmt.Errorf("%w: title is required", ErrValidation)
	}

	return nil
}

func validateDueDate(dueDate string) error {
	if strings.TrimSpace(dueDate) == "" {
		return nil
	}

	if _, err := time.Parse("2006-01-02", dueDate); err != nil {
		return fmt.Errorf("%w: due_date must be in YYYY-MM-DD format", ErrValidation)
	}

	return nil
}
