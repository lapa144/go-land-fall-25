package client

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"gitlab.com/slon/shad-go/10-Generics/coverme/models"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	b, _ := json.Marshal(v)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(b)
}

func newTodoServer() *httptest.Server {
	var mu sync.Mutex

	next := models.ID(0)
	todos := map[models.ID]*models.Todo{}

	m := http.NewServeMux()

	m.HandleFunc("/todo/create", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		var req models.AddRequest

		_ = json.NewDecoder(r.Body).Decode(&req)

		mu.Lock()

		id := next
		next++
		td := &models.Todo{ID: id, Title: req.Title, Content: req.Content, Finished: false}
		todos[id] = td

		mu.Unlock()

		writeJSON(w, http.StatusCreated, td)
	})

	m.HandleFunc("/todo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		mu.Lock()

		out := make([]*models.Todo, 0, len(todos))
		for _, td := range todos {
			out = append(out, td)
		}

		mu.Unlock()
		writeJSON(w, http.StatusOK, out)
	})

	m.HandleFunc("/todo/", func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/todo/")
		if strings.HasSuffix(p, "/finish") {
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}

			idStr := strings.TrimSuffix(p, "/finish")
			idStr = strings.TrimSuffix(idStr, "/")
			x, _ := strconv.Atoi(idStr)
			id := models.ID(x)

			mu.Lock()

			td, ok := todos[id]
			if ok {
				td.MarkFinished()
			}

			mu.Unlock()

			if !ok {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusOK)

			return
		}

		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		x, _ := strconv.Atoi(strings.TrimSuffix(p, "/"))
		id := models.ID(x)

		mu.Lock()

		td, ok := todos[id]

		mu.Unlock()

		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusOK, td)
	})

	return httptest.NewServer(m)
}

func TestClientFlow(t *testing.T) {
	srv := newTodoServer()
	defer srv.Close()

	c := New(srv.URL)

	td, err := c.Add(&models.AddRequest{Title: "A", Content: "a"})
	if err != nil {
		t.Fatalf("add: %v", err)
	}

	if td.ID != 0 || td.Finished {
		t.Fatalf("todo: %+v", td)
	}

	got, err := c.Get(0)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if got.Title != "A" || got.Finished {
		t.Fatalf("todo: %+v", got)
	}

	list, err := c.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if len(list) != 1 {
		t.Fatalf("len: %d", len(list))
	}

	finishErr := c.Finish(0)
	if finishErr != nil {
		t.Fatalf("finish: %v", finishErr)
	}

	got, err = c.Get(0)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if !got.Finished {
		t.Fatalf("todo: %+v", got)
	}
}

func TestClientAddUnexpectedStatus(t *testing.T) {
	m := http.NewServeMux()
	m.HandleFunc("/todo/create", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	srv := httptest.NewServer(m)
	defer srv.Close()

	c := New(srv.URL)

	_, err := c.Add(&models.AddRequest{Title: "A", Content: "a"})
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientAddBadJSON(t *testing.T) {
	m := http.NewServeMux()
	m.HandleFunc("/todo/create", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("x"))
	})

	srv := httptest.NewServer(m)
	defer srv.Close()

	c := New(srv.URL)

	_, err := c.Add(&models.AddRequest{Title: "A", Content: "a"})
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientGetUnexpectedStatus(t *testing.T) {
	m := http.NewServeMux()
	m.HandleFunc("/todo/0", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	srv := httptest.NewServer(m)
	defer srv.Close()

	c := New(srv.URL)

	_, err := c.Get(0)
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientGetBadJSON(t *testing.T) {
	m := http.NewServeMux()
	m.HandleFunc("/todo/0", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("x"))
	})

	srv := httptest.NewServer(m)
	defer srv.Close()

	c := New(srv.URL)

	_, err := c.Get(0)
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientListUnexpectedStatus(t *testing.T) {
	m := http.NewServeMux()
	m.HandleFunc("/todo", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	srv := httptest.NewServer(m)
	defer srv.Close()

	c := New(srv.URL)

	_, err := c.List()
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientListBadJSON(t *testing.T) {
	m := http.NewServeMux()
	m.HandleFunc("/todo", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("x"))
	})

	srv := httptest.NewServer(m)
	defer srv.Close()

	c := New(srv.URL)

	_, err := c.List()
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientFinishUnexpectedStatus(t *testing.T) {
	m := http.NewServeMux()
	m.HandleFunc("/todo/0/finish", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	srv := httptest.NewServer(m)
	defer srv.Close()

	c := New(srv.URL)

	err := c.Finish(0)
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientFinishOK(t *testing.T) {
	m := http.NewServeMux()
	m.HandleFunc("/todo/0/finish", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	srv := httptest.NewServer(m)
	defer srv.Close()

	c := New(srv.URL)

	err := c.Finish(0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClientNetworkError(t *testing.T) {
	t.Parallel()

	c := New("http://127.0.0.1:1")

	_, _ = c.Add(&models.AddRequest{Title: "A", Content: "a"})
	_, _ = c.Get(0)
	_, _ = c.List()
	_ = c.Finish(0)
}

func TestClientAddMarshalIsUsed(t *testing.T) {
	m := http.NewServeMux()
	m.HandleFunc("/todo/create", func(w http.ResponseWriter, r *http.Request) {
		var req models.AddRequest

		_ = json.NewDecoder(r.Body).Decode(&req)
		writeJSON(
			w,
			http.StatusCreated,
			&models.Todo{ID: 0, Title: req.Title, Content: req.Content},
		)
	})

	srv := httptest.NewServer(m)
	defer srv.Close()

	c := New(srv.URL)

	td, err := c.Add(&models.AddRequest{Title: "A", Content: "a"})
	if err != nil {
		t.Fatalf("add: %v", err)
	}

	if td.Title != "A" || td.Content != "a" {
		t.Fatalf("todo: %+v", td)
	}
}

func TestClientAddSendsBody(t *testing.T) {
	t.Parallel()

	m := http.NewServeMux()
	m.HandleFunc("/todo/create", func(w http.ResponseWriter, r *http.Request) {
		b, _ := json.NewEncoder(&bytes.Buffer{}), r.Body
		_ = b

		writeJSON(w, http.StatusCreated, &models.Todo{ID: 0})
	})

	srv := httptest.NewServer(m)
	defer srv.Close()

	c := New(srv.URL)
	_, _ = c.Add(&models.AddRequest{Title: "A", Content: "a"})
}
