package main

import (
	"fmt"
	"log"
	"net/http"

	"demo-go-rebuild/internal/config"
	"demo-go-rebuild/internal/database"
	"demo-go-rebuild/internal/handlers"
	"demo-go-rebuild/internal/services"
)

func main() {
	cfg := config.Load()
	store := database.Connect()
	todoService := services.NewTodoService(store)
	todoHandler := handlers.NewTodoHandler(todoService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", todoHandler.Health)
	mux.HandleFunc("GET /api/v1/todos", todoHandler.List)
	mux.HandleFunc("POST /api/v1/todos", todoHandler.Create)
	mux.HandleFunc("GET /api/v1/todos/{id}", todoHandler.Get)
	mux.HandleFunc("PATCH /api/v1/todos/{id}", todoHandler.Update)
	mux.HandleFunc("DELETE /api/v1/todos/{id}", todoHandler.Delete)

	addr := ":" + cfg.ServerPort
	fmt.Printf("demo-go-rebuild listening on %s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
