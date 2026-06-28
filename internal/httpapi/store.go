package httpapi

import (
	"context"

	"todoapp/internal/models"
)

type TodoStore interface {
	ListTodos(ctx context.Context) ([]models.Todo, error)
	CreateTodo(ctx context.Context, title string) (models.Todo, error)
	UpdateTodo(ctx context.Context, id int64, params models.UpdateTodoParams) (models.Todo, error)
	DeleteTodo(ctx context.Context, id int64) error
}
