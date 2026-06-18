package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"todoapp/internal/models"

	_ "modernc.org/sqlite"
)

var (
	ErrInvalidTitle = errors.New("title is required")
	ErrNotFound     = errors.New("todo not found")
)

type Store struct {
	database *sql.DB
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}

	database, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	store := &Store{database: database}
	if err := store.initSchema(context.Background()); err != nil {
		database.Close()
		return nil, err
	}

	return store, nil
}

func (store *Store) Close() error {
	return store.database.Close()
}

func (store *Store) initSchema(ctx context.Context) error {
	statements := []string{
		`PRAGMA foreign_keys = ON`,
		`PRAGMA journal_mode = WAL`,
		`CREATE TABLE IF NOT EXISTS todos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			completed INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_todos_completed ON todos(completed)`,
	}

	for _, statement := range statements {
		if _, err := store.database.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("initialize schema: %w", err)
		}
	}

	return nil
}

func (store *Store) ListTodos(ctx context.Context) ([]models.Todo, error) {
	rows, err := store.database.QueryContext(ctx, `
		SELECT id, title, completed, created_at, updated_at
		FROM todos
		ORDER BY completed ASC, updated_at DESC, id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list todos: %w", err)
	}
	defer rows.Close()

	todos := make([]models.Todo, 0)
	for rows.Next() {
		var todo models.Todo
		if err := rows.Scan(&todo.ID, &todo.Title, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan todo: %w", err)
		}
		todos = append(todos, todo)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate todos: %w", err)
	}

	return todos, nil
}

func (store *Store) CreateTodo(ctx context.Context, title string) (models.Todo, error) {
	trimmedTitle := strings.TrimSpace(title)
	if trimmedTitle == "" {
		return models.Todo{}, ErrInvalidTitle
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := store.database.ExecContext(ctx, `
		INSERT INTO todos (title, completed, created_at, updated_at)
		VALUES (?, 0, ?, ?)
	`, trimmedTitle, now, now)
	if err != nil {
		return models.Todo{}, fmt.Errorf("create todo: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Todo{}, fmt.Errorf("read todo id: %w", err)
	}

	return store.GetTodo(ctx, id)
}

func (store *Store) GetTodo(ctx context.Context, id int64) (models.Todo, error) {
	var todo models.Todo
	err := store.database.QueryRowContext(ctx, `
		SELECT id, title, completed, created_at, updated_at
		FROM todos
		WHERE id = ?
	`, id).Scan(&todo.ID, &todo.Title, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Todo{}, ErrNotFound
	}
	if err != nil {
		return models.Todo{}, fmt.Errorf("get todo: %w", err)
	}

	return todo, nil
}

func (store *Store) UpdateTodo(ctx context.Context, id int64, params models.UpdateTodoParams) (models.Todo, error) {
	todo, err := store.GetTodo(ctx, id)
	if err != nil {
		return models.Todo{}, err
	}

	if params.Title != nil {
		trimmedTitle := strings.TrimSpace(*params.Title)
		if trimmedTitle == "" {
			return models.Todo{}, ErrInvalidTitle
		}
		todo.Title = trimmedTitle
	}

	if params.Completed != nil {
		todo.Completed = *params.Completed
	}

	todo.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	_, err = store.database.ExecContext(ctx, `
		UPDATE todos
		SET title = ?, completed = ?, updated_at = ?
		WHERE id = ?
	`, todo.Title, todo.Completed, todo.UpdatedAt, id)
	if err != nil {
		return models.Todo{}, fmt.Errorf("update todo: %w", err)
	}

	return todo, nil
}

func (store *Store) DeleteTodo(ctx context.Context, id int64) error {
	result, err := store.database.ExecContext(ctx, `DELETE FROM todos WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read deleted rows: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanTodo(row scanner) (models.Todo, error) {
	var todo models.Todo
	var completed int

	if err := row.Scan(&todo.ID, &todo.Title, &completed, &todo.CreatedAt, &todo.UpdatedAt); err != nil {
		return models.Todo{}, err
	}

	todo.Completed = completed == 1
	return todo, nil
}
