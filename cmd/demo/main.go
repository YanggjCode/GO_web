package main

import (
	"fmt"
	"log"
	"net/http"

	"demo-go-rebuild/internal/config"
	"demo-go-rebuild/internal/database"
	"demo-go-rebuild/internal/handlers"
	"demo-go-rebuild/internal/middleware"
	"demo-go-rebuild/internal/services"
)

func main() {
	cfg := config.Load()
	store, err := database.Connect(cfg.SQLitePath)
	if err != nil {
		log.Fatalf("open sqlite: %v", err)
	}
	defer store.Close()
	todoService := services.NewTodoService(store)
	todoHandler := handlers.NewTodoHandler(todoService)
	authService := services.NewAuthService(store)
	authHandler := handlers.NewAuthHandler(authService)
	protect := middleware.RequireToken(authService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handlers.IndexPage)
	mux.HandleFunc("GET /app.js", handlers.AppScript)
	mux.HandleFunc("GET /style.css", handlers.AppStyle)
	mux.HandleFunc("GET /api/v1/health", todoHandler.Health)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.Handle("GET /api/v1/auth/me", protect(http.HandlerFunc(authHandler.Me)))
	mux.Handle("GET /api/v1/todos", protect(http.HandlerFunc(todoHandler.List)))
	mux.Handle("POST /api/v1/todos", protect(http.HandlerFunc(todoHandler.Create)))
	mux.Handle("GET /api/v1/todos/{id}", protect(http.HandlerFunc(todoHandler.Get)))
	mux.Handle("PATCH /api/v1/todos/{id}", protect(http.HandlerFunc(todoHandler.Update)))
	mux.Handle("DELETE /api/v1/todos/{id}", protect(http.HandlerFunc(todoHandler.Delete)))

	addr := ":" + cfg.ServerPort
	fmt.Printf("demo-go-rebuild listening on %s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
