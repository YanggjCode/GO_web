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
	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func migrate(db *sql.DB) error {
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL UNIQUE,
			password TEXT NOT NULL
		)
	`); err != nil {
		return err
	}
	if _, err := db.Exec(`
		INSERT OR IGNORE INTO users (username, password) VALUES
			('demo', '123456'),
			('other', '123456')
	`); err != nil {
		return err
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS todos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			done INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL
		)
	`); err != nil {
		return err
	}
	hasUserID, err := hasColumn(db, "todos", "user_id")
	if err != nil {
		return err
	}
	if !hasUserID {
		if _, err := db.Exec(`ALTER TABLE todos ADD COLUMN user_id INTEGER NOT NULL DEFAULT 1`); err != nil {
			return err
		}
	}
	return nil
}

func hasColumn(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt any
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) GetUserByUsername(username string) (models.User, bool, error) {
	row := s.db.QueryRow(`SELECT id, username, password FROM users WHERE username = ?`, username)
	var user models.User
	if err := row.Scan(&user.ID, &user.Username, &user.Password); err != nil {
		if err == sql.ErrNoRows {
			return models.User{}, false, nil
		}
		return models.User{}, false, err
	}
	return user, true, nil
}

func (s *Store) ListTodos(userID uint, query models.ListTodosQuery) ([]models.Todo, error) {
	sqlText := `SELECT id, user_id, title, done, created_at FROM todos WHERE user_id = ?`
	args := []any{userID}
	if query.Keyword != "" {
		sqlText += ` AND instr(title, ?) > 0`
		args = append(args, query.Keyword)
	}
	if query.Done != nil {
		doneInt := 0
		if *query.Done {
			doneInt = 1
		}
		sqlText += ` AND done = ?`
		args = append(args, doneInt)
	}
	sqlText += ` ORDER BY id`

	rows, err := s.db.Query(sqlText, args...)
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

func (s *Store) CreateTodo(userID uint, title string) (models.Todo, error) {
	now := time.Now()
	res, err := s.db.Exec(
		`INSERT INTO todos (user_id, title, done, created_at) VALUES (?, ?, 0, ?)`,
		userID,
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
		UserID:    userID,
		Title:     title,
		Done:      false,
		CreatedAt: now,
	}, nil
}

func (s *Store) GetTodo(userID, id uint) (models.Todo, bool, error) {
	row := s.db.QueryRow(
		`SELECT id, user_id, title, done, created_at FROM todos WHERE user_id = ? AND id = ?`,
		userID,
		id,
	)
	todo, err := scanTodo(row)
	if err == sql.ErrNoRows {
		return models.Todo{}, false, nil
	}
	if err != nil {
		return models.Todo{}, false, err
	}
	return todo, true, nil
}

func (s *Store) UpdateTodo(userID, id uint, title *string, done *bool) (models.Todo, bool, error) {
	todo, ok, err := s.GetTodo(userID, id)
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
	if _, err := s.db.Exec(
		`UPDATE todos SET title = ?, done = ? WHERE user_id = ? AND id = ?`,
		todo.Title,
		doneInt,
		userID,
		id,
	); err != nil {
		return models.Todo{}, false, err
	}
	return todo, true, nil
}

func (s *Store) DeleteTodo(userID, id uint) (bool, error) {
	res, err := s.db.Exec(`DELETE FROM todos WHERE user_id = ? AND id = ?`, userID, id)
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
	if err := row.Scan(&todo.ID, &todo.UserID, &todo.Title, &doneInt, &created); err != nil {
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
