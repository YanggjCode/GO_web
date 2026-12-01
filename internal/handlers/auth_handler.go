package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"demo-go-rebuild/internal/middleware"
	"demo-go-rebuild/internal/models"
	"demo-go-rebuild/internal/services"
	"demo-go-rebuild/pkg/response"
)

type AuthHandler struct {
	auth *services.AuthService
}

func NewAuthHandler(auth *services.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "请求参数错误")
		return
	}

	token, err := h.auth.Login(strings.TrimSpace(req.Username), req.Password)
	if err != nil {
		if errors.Is(err, services.ErrBadLogin) {
			response.Unauthorized(w, err.Error())
			return
		}
		response.InternalError(w, err.Error())
		return
	}

	response.Success(w, models.LoginResponse{
		Token: token,
		User:  models.UserResponse{Username: strings.TrimSpace(req.Username)},
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	response.Success(w, models.UserResponse{Username: middleware.Username(r)})
}
