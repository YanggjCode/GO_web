package services

import (
	"errors"
	"strings"

	"demo-go-rebuild/internal/database"
	"demo-go-rebuild/internal/models"
)

var (
	ErrEmptyTitle = errors.New("标题不能为空")
	ErrNotFound   = errors.New("待办不存在")
	ErrNoFields   = errors.New("没有要修改的字段")
)

type TodoService struct {
	store *database.Store
}

func NewTodoService(store *database.Store) *TodoService {
	return &TodoService{store: store}
}

func (s *TodoService) List(userID uint, query models.ListTodosQuery) ([]models.Todo, error) {
	query.Keyword = strings.TrimSpace(query.Keyword)
	return s.store.ListTodos(userID, query)
}

func (s *TodoService) Get(userID, id uint) (*models.Todo, error) {
	todo, ok, err := s.store.GetTodo(userID, id)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotFound
	}
	return &todo, nil
}

func (s *TodoService) Create(userID uint, req *models.CreateTodoRequest) (*models.Todo, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, ErrEmptyTitle
	}

	todo, err := s.store.CreateTodo(userID, title)
	if err != nil {
		return nil, err
	}
	return &todo, nil
}

func (s *TodoService) Update(userID, id uint, req *models.UpdateTodoRequest) (*models.Todo, error) {
	if req.Title == nil && req.Done == nil {
		return nil, ErrNoFields
	}

	var title *string
	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		if trimmed == "" {
			return nil, ErrEmptyTitle
		}
		title = &trimmed
	}

	todo, ok, err := s.store.UpdateTodo(userID, id, title, req.Done)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotFound
	}
	return &todo, nil
}

func (s *TodoService) Delete(userID, id uint) error {
	ok, err := s.store.DeleteTodo(userID, id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}
