package handlers

import (
	"encoding/json"
	"net/http"

	"demo-go-rebuild/internal/models"
	"demo-go-rebuild/internal/services"
	"demo-go-rebuild/pkg/response"
)

type TodoHandler struct {
	service *services.TodoService
}

func NewTodoHandler(service *services.TodoService) *TodoHandler {
	return &TodoHandler{service: service}
}

func (h *TodoHandler) Health(w http.ResponseWriter, r *http.Request) {
	response.Success(w, map[string]string{
		"status": "ok",
		"name":   "demo-go-rebuild",
	})
}

func (h *TodoHandler) List(w http.ResponseWriter, r *http.Request) {
	todos, err := h.service.List()
	if err != nil {
		response.InternalError(w, err.Error())
		return
	}
	response.Success(w, todos)
}

func (h *TodoHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "请求参数错误")
		return
	}

	todo, err := h.service.Create(&req)
	if err != nil {
		response.BadRequest(w, err.Error())
		return
	}
	response.Created(w, todo)
}
