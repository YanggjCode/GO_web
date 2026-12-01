package services

import (
	"fmt"
	"strings"

	"demo-go-rebuild/internal/database"
	"demo-go-rebuild/internal/models"
)

type TodoService struct {
	store *database.Store
}

func NewTodoService(store *database.Store) *TodoService {
	return &TodoService{store: store}
}

func (s *TodoService) List() ([]models.Todo, error) {
	return s.store.ListTodos(), nil
}

func (s *TodoService) Create(req *models.CreateTodoRequest) (*models.Todo, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, fmt.Errorf("标题不能为空")
	}

	todo := s.store.CreateTodo(title)
	return &todo, nil
}
