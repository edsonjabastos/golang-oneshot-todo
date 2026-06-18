package db

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"todoapp/internal/models"
)

func TestStoreCRUD(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "todos.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	ctx := context.Background()

	created, err := store.CreateTodo(ctx, "  write api  ")
	if err != nil {
		t.Fatalf("create todo: %v", err)
	}
	if created.ID == 0 || created.Title != "write api" || created.Completed {
		t.Fatalf("unexpected created todo: %+v", created)
	}

	todos, err := store.ListTodos(ctx)
	if err != nil {
		t.Fatalf("list todos: %v", err)
	}
	if len(todos) != 1 {
		t.Fatalf("expected 1 todo, got %d", len(todos))
	}

	nextTitle := "write tests"
	completed := true
	updated, err := store.UpdateTodo(ctx, created.ID, models.UpdateTodoParams{
		Title:     &nextTitle,
		Completed: &completed,
	})
	if err != nil {
		t.Fatalf("update todo: %v", err)
	}
	if updated.Title != nextTitle || !updated.Completed {
		t.Fatalf("unexpected updated todo: %+v", updated)
	}

	if err := store.DeleteTodo(ctx, created.ID); err != nil {
		t.Fatalf("delete todo: %v", err)
	}

	if _, err := store.GetTodo(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestStoreRejectsBlankTitle(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "todos.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	if _, err := store.CreateTodo(context.Background(), "   "); !errors.Is(err, ErrInvalidTitle) {
		t.Fatalf("expected ErrInvalidTitle, got %v", err)
	}
}
