package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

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
		writeServiceError(w, err)
		return
	}
	response.Created(w, todo)
}

func (h *TodoHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := todoID(r)
	if err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	todo, err := h.service.Get(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.Success(w, todo)
}

func (h *TodoHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := todoID(r)
	if err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	var req models.UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "请求参数错误")
		return
	}

	todo, err := h.service.Update(id, &req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.Success(w, todo)
}

func (h *TodoHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := todoID(r)
	if err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	if err := h.service.Delete(id); err != nil {
		writeServiceError(w, err)
		return
	}
	response.Success(w, map[string]uint{"id": id})
}

func todoID(r *http.Request) (uint, error) {
	n, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || n == 0 {
		return 0, errors.New("无效的待办编号")
	}
	return uint(n), nil
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrNotFound):
		response.NotFound(w, err.Error())
	case errors.Is(err, services.ErrEmptyTitle), errors.Is(err, services.ErrNoFields):
		response.BadRequest(w, err.Error())
	default:
		response.InternalError(w, err.Error())
	}
}
