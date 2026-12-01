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
