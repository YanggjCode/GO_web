package database

import (
	"database/sql"
	"time"

	"demo-go-rebuild/internal/models"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Connect(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS todos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			done INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL
		)
	`); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) ListTodos() ([]models.Todo, error) {
	rows, err := s.db.Query(`SELECT id, title, done, created_at FROM todos ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	todos := make([]models.Todo, 0)
	for rows.Next() {
		todo, err := scanTodo(rows)
		if err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}
	return todos, rows.Err()
}

func (s *Store) CreateTodo(title string) (models.Todo, error) {
	now := time.Now()
	res, err := s.db.Exec(
		`INSERT INTO todos (title, done, created_at) VALUES (?, 0, ?)`,
		title,
		now.Format(time.RFC3339Nano),
	)
	if err != nil {
		return models.Todo{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return models.Todo{}, err
	}
	return models.Todo{
		ID:        uint(id),
		Title:     title,
		Done:      false,
		CreatedAt: now,
	}, nil
}

func (s *Store) GetTodo(id uint) (models.Todo, bool, error) {
	row := s.db.QueryRow(`SELECT id, title, done, created_at FROM todos WHERE id = ?`, id)
	todo, err := scanTodo(row)
	if err == sql.ErrNoRows {
		return models.Todo{}, false, nil
	}
	if err != nil {
		return models.Todo{}, false, err
	}
	return todo, true, nil
}

func (s *Store) UpdateTodo(id uint, title *string, done *bool) (models.Todo, bool, error) {
	todo, ok, err := s.GetTodo(id)
	if err != nil || !ok {
		return models.Todo{}, ok, err
	}
	if title != nil {
		todo.Title = *title
	}
	if done != nil {
		todo.Done = *done
	}
	doneInt := 0
	if todo.Done {
		doneInt = 1
	}
	if _, err := s.db.Exec(`UPDATE todos SET title = ?, done = ? WHERE id = ?`, todo.Title, doneInt, id); err != nil {
		return models.Todo{}, false, err
	}
	return todo, true, nil
}

func (s *Store) DeleteTodo(id uint) (bool, error) {
	res, err := s.db.Exec(`DELETE FROM todos WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTodo(row rowScanner) (models.Todo, error) {
	var todo models.Todo
	var doneInt int
	var created string
	if err := row.Scan(&todo.ID, &todo.Title, &doneInt, &created); err != nil {
		return models.Todo{}, err
	}
	todo.Done = doneInt != 0
	parsed, err := time.Parse(time.RFC3339Nano, created)
	if err != nil {
		parsed, err = time.Parse(time.RFC3339, created)
		if err != nil {
			return models.Todo{}, err
		}
	}
	todo.CreatedAt = parsed
	return todo, nil
}
