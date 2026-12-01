package database

import (
	"sync"
	"time"

	"demo-go-rebuild/internal/models"
)

type Store struct {
	mu     sync.RWMutex
	nextID uint
	todos  []models.Todo
}

func Connect() *Store {
	return &Store{
		nextID: 1,
		todos:  make([]models.Todo, 0),
	}
}

func (s *Store) ListTodos() []models.Todo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]models.Todo, len(s.todos))
	copy(out, s.todos)
	return out
}

func (s *Store) CreateTodo(title string) models.Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo := models.Todo{
		ID:        s.nextID,
		Title:     title,
		Done:      false,
		CreatedAt: time.Now(),
	}
	s.nextID++
	s.todos = append(s.todos, todo)
	return todo
}

func (s *Store) GetTodo(id uint) (models.Todo, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	i := s.findIndex(id)
	if i < 0 {
		return models.Todo{}, false
	}
	return s.todos[i], true
}

func (s *Store) UpdateTodo(id uint, title *string, done *bool) (models.Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.findIndex(id)
	if i < 0 {
		return models.Todo{}, false
	}
	if title != nil {
		s.todos[i].Title = *title
	}
	if done != nil {
		s.todos[i].Done = *done
	}
	return s.todos[i], true
}

func (s *Store) DeleteTodo(id uint) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.findIndex(id)
	if i < 0 {
		return false
	}
	s.todos = append(s.todos[:i], s.todos[i+1:]...)
	return true
}

func (s *Store) findIndex(id uint) int {
	for i := range s.todos {
		if s.todos[i].ID == id {
			return i
		}
	}
	return -1
}
