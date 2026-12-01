package models

import "time"

type Todo struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"-"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateTodoRequest struct {
	Title string `json:"title"`
}

type UpdateTodoRequest struct {
	Title *string `json:"title"`
	Done  *bool   `json:"done"`
}

type ListTodosQuery struct {
	Keyword string
	Done    *bool
}
