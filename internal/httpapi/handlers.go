package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"todoapp/internal/db"
	"todoapp/internal/models"
)

type Handler struct {
	store TodoStore
}

func New(store TodoStore) *Handler {
	return &Handler{store: store}
}

func (handler *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/health", handler.health)
	mux.HandleFunc("/api/todos", handler.todos)
	mux.HandleFunc("/api/todos/", handler.todoByID)
}

func (handler *Handler) health(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeError(response, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	writeJSON(response, http.StatusOK, map[string]string{"status": "ok"})
}

func (handler *Handler) todos(response http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodGet:
		handler.listTodos(response, request)
	case http.MethodPost:
		handler.createTodo(response, request)
	default:
		writeError(response, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (handler *Handler) todoByID(response http.ResponseWriter, request *http.Request) {
	id, ok := parseTodoID(request.URL.Path)
	if !ok {
		writeError(response, http.StatusNotFound, "todo not found")
		return
	}

	switch request.Method {
	case http.MethodPatch:
		handler.updateTodo(response, request, id)
	case http.MethodDelete:
		handler.deleteTodo(response, request, id)
	default:
		writeError(response, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (handler *Handler) listTodos(response http.ResponseWriter, request *http.Request) {
	todos, err := handler.store.ListTodos(request.Context())
	if err != nil {
		writeError(response, http.StatusInternalServerError, "could not list todos")
		return
	}

	writeJSON(response, http.StatusOK, map[string][]models.Todo{"todos": todos})
}

func (handler *Handler) createTodo(response http.ResponseWriter, request *http.Request) {
	var payload struct {
		Title string `json:"title"`
	}
	if err := decodeJSON(response, request, &payload); err != nil {
		writeError(response, http.StatusBadRequest, "invalid JSON body")
		return
	}

	todo, err := handler.store.CreateTodo(request.Context(), payload.Title)
	if errors.Is(err, db.ErrInvalidTitle) {
		writeError(response, http.StatusBadRequest, err.Error())
		return
	} else if err != nil {
		writeError(response, http.StatusInternalServerError, "could not create todo")
		return
	}

	writeJSON(response, http.StatusCreated, todo)
}

func (handler *Handler) updateTodo(response http.ResponseWriter, request *http.Request, id int64) {
	var payload struct {
		Title     *string `json:"title"`
		Completed *bool   `json:"completed"`
	}
	if err := decodeJSON(response, request, &payload); err != nil {
		writeError(response, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if payload.Title == nil && payload.Completed == nil {
		writeError(response, http.StatusBadRequest, "nothing to update")
		return
	}

	todo, err := handler.store.UpdateTodo(request.Context(), id, models.UpdateTodoParams{
		Title:     payload.Title,
		Completed: payload.Completed,
	})
	if errors.Is(err, db.ErrNotFound) {
		writeError(response, http.StatusNotFound, "todo not found")
		return
	}
	if errors.Is(err, db.ErrInvalidTitle) {
		writeError(response, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		writeError(response, http.StatusInternalServerError, "could not update todo")
		return
	}

	writeJSON(response, http.StatusOK, todo)
}

func (handler *Handler) deleteTodo(response http.ResponseWriter, request *http.Request, id int64) {
	if err := handler.store.DeleteTodo(request.Context(), id); errors.Is(err, db.ErrNotFound) {
		writeError(response, http.StatusNotFound, "todo not found")
		return
	} else if err != nil {
		writeError(response, http.StatusInternalServerError, "could not delete todo")
		return
	}

	response.WriteHeader(http.StatusNoContent)
}

func parseTodoID(path string) (int64, bool) {
	value := strings.TrimPrefix(path, "/api/todos/")
	if value == "" || strings.Contains(value, "/") {
		return 0, false
	}

	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}

	return id, true
}

func decodeJSON(response http.ResponseWriter, request *http.Request, target any) error {
	request.Body = http.MaxBytesReader(response, request.Body, 1<<20)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return err
	}

	return nil
}

func writeJSON(response http.ResponseWriter, status int, payload any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(payload)
}

func writeError(response http.ResponseWriter, status int, message string) {
	writeJSON(response, status, map[string]string{"error": message})
}
