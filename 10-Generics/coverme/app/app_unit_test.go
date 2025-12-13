package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"gitlab.com/slon/shad-go/10-Generics/coverme/models"
)

type storageMock struct {
	add    func(string, string) (*models.Todo, error)
	get    func(models.ID) (*models.Todo, error)
	all    func() ([]*models.Todo, error)
	finish func(models.ID) error
}

func (s storageMock) AddTodo(t, c string) (*models.Todo, error) {
	if s.add != nil {
		return s.add(t, c)
	}

	return nil, errors.New("no impl")
}

func (s storageMock) GetTodo(id models.ID) (*models.Todo, error) {
	if s.get != nil {
		return s.get(id)
	}

	return nil, errors.New("no impl")
}

func (s storageMock) GetAll() ([]*models.Todo, error) {
	if s.all != nil {
		return s.all()
	}

	return nil, errors.New("no impl")
}

func (s storageMock) FinishTodo(id models.ID) error {
	if s.finish != nil {
		return s.finish(id)
	}

	return errors.New("no impl")
}

func newTestApp(db models.Storage) *App {
	a := New(db)
	a.initRoutes()

	return a
}

func TestStatus(t *testing.T) {
	a := newTestApp(models.NewInMemoryStorage())
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	a.router.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("code: %d", w.Code)
	}

	var s string
	if err := json.Unmarshal(w.Body.Bytes(), &s); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if s != "API is up and working!" {
		t.Fatalf("body: %q", s)
	}
}

func TestAddTodoBadJSON(t *testing.T) {
	a := newTestApp(models.NewInMemoryStorage())
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/todo/create", bytes.NewBufferString("{"))

	a.router.ServeHTTP(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("code: %d", w.Code)
	}

	if w.Body.String() != "payload is required" {
		t.Fatalf("body: %q", w.Body.String())
	}
}

func TestAddTodoEmptyTitle(t *testing.T) {
	a := newTestApp(models.NewInMemoryStorage())
	w := httptest.NewRecorder()
	r := httptest.NewRequest(
		http.MethodPost,
		"/todo/create",
		bytes.NewBufferString(`{"title":"","content":"x"}`),
	)

	a.router.ServeHTTP(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("code: %d", w.Code)
	}

	if w.Body.String() != "title is required" {
		t.Fatalf("body: %q", w.Body.String())
	}
}

func TestAddTodoServerError(t *testing.T) {
	db := storageMock{
		add: func(string, string) (*models.Todo, error) {
			return nil, errors.New("x")
		},
	}
	a := newTestApp(db)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(
		http.MethodPost,
		"/todo/create",
		bytes.NewBufferString(`{"title":"A","content":"a"}`),
	)

	a.router.ServeHTTP(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("code: %d", w.Code)
	}
}

func TestListServerError(t *testing.T) {
	db := storageMock{
		all: func() ([]*models.Todo, error) {
			return nil, errors.New("x")
		},
	}
	a := newTestApp(db)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/todo", nil)

	a.router.ServeHTTP(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("code: %d", w.Code)
	}
}

func TestGetTodoBadID(t *testing.T) {
	a := newTestApp(models.NewInMemoryStorage())
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/todo/x", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "x"})

	a.getTodo(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("code: %d", w.Code)
	}

	if w.Body.String() != "ID must be an int" {
		t.Fatalf("body: %q", w.Body.String())
	}
}

func TestFinishTodoBadID(t *testing.T) {
	a := newTestApp(models.NewInMemoryStorage())
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/todo/x/finish", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "x"})

	a.finishTodo(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("code: %d", w.Code)
	}

	if w.Body.String() != "ID must be an int" {
		t.Fatalf("body: %q", w.Body.String())
	}
}

func TestGetTodoServerError(t *testing.T) {
	a := newTestApp(models.NewInMemoryStorage())
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/todo/123", nil)

	a.router.ServeHTTP(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("code: %d", w.Code)
	}
}

func TestFinishTodoServerError(t *testing.T) {
	a := newTestApp(models.NewInMemoryStorage())
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/todo/123/finish", nil)

	a.router.ServeHTTP(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("code: %d", w.Code)
	}
}

func TestFlow(t *testing.T) {
	a := newTestApp(models.NewInMemoryStorage())

	w := httptest.NewRecorder()
	r := httptest.NewRequest(
		http.MethodPost,
		"/todo/create",
		bytes.NewBufferString(`{"title":"A","content":"a"}`),
	)
	a.router.ServeHTTP(w, r)

	if w.Code != http.StatusCreated {
		t.Fatalf("code: %d", w.Code)
	}

	var created models.Todo
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if created.ID != 0 || created.Title != "A" || created.Content != "a" || created.Finished {
		t.Fatalf("todo: %+v", created)
	}

	w = httptest.NewRecorder()
	r = httptest.NewRequest(http.MethodGet, "/todo/0", nil)
	a.router.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("code: %d", w.Code)
	}

	var got models.Todo
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if got.ID != 0 || got.Finished {
		t.Fatalf("todo: %+v", got)
	}

	w = httptest.NewRecorder()
	r = httptest.NewRequest(http.MethodGet, "/todo", nil)
	a.router.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("code: %d", w.Code)
	}

	var list []models.Todo
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if len(list) != 1 {
		t.Fatalf("len: %d", len(list))
	}

	w = httptest.NewRecorder()
	r = httptest.NewRequest(http.MethodPost, "/todo/0/finish", nil)
	a.router.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("code: %d", w.Code)
	}

	w = httptest.NewRecorder()
	r = httptest.NewRequest(http.MethodGet, "/todo/0", nil)
	a.router.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("code: %d", w.Code)
	}

	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if !got.Finished {
		t.Fatalf("todo: %+v", got)
	}
}

func TestRunBadAddr(t *testing.T) {
	t.Parallel()

	a := New(models.NewInMemoryStorage())
	a.initRoutes()
	a.run("bad")
}
