package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"todoapp/internal/db"
	"todoapp/internal/models"
)

func TestHandlersCRUD(t *testing.T) {
	store, err := db.Open(filepath.Join(t.TempDir(), "todos.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	mux := http.NewServeMux()
	New(store).Register(mux)

	health := httptest.NewRecorder()
	mux.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("health status = %d", health.Code)
	}

	create := httptest.NewRecorder()
	mux.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/api/todos", bytes.NewBufferString(`{"title":"ship app"}`)))
	if create.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", create.Code, create.Body.String())
	}

	var todo models.Todo
	if err := json.NewDecoder(create.Body).Decode(&todo); err != nil {
		t.Fatalf("decode created todo: %v", err)
	}
	if todo.ID == 0 || todo.Title != "ship app" || todo.Completed {
		t.Fatalf("unexpected created todo: %+v", todo)
	}

	patch := httptest.NewRecorder()
	mux.ServeHTTP(patch, httptest.NewRequest(http.MethodPatch, "/api/todos/1", bytes.NewBufferString(`{"completed":true}`)))
	if patch.Code != http.StatusOK {
		t.Fatalf("patch status = %d, body = %s", patch.Code, patch.Body.String())
	}

	var updated models.Todo
	if err := json.NewDecoder(patch.Body).Decode(&updated); err != nil {
		t.Fatalf("decode updated todo: %v", err)
	}
	if !updated.Completed {
		t.Fatalf("todo should be completed: %+v", updated)
	}

	list := httptest.NewRecorder()
	mux.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/todos", nil))
	if list.Code != http.StatusOK {
		t.Fatalf("list status = %d", list.Code)
	}

	deleteResponse := httptest.NewRecorder()
	mux.ServeHTTP(deleteResponse, httptest.NewRequest(http.MethodDelete, "/api/todos/1", nil))
	if deleteResponse.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d", deleteResponse.Code)
	}
}
