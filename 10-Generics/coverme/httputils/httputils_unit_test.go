package httputils

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRespondJSONOK(t *testing.T) {
	w := httptest.NewRecorder()
	data := map[string]int{"a": 1}

	err := RespondJSON(w, http.StatusCreated, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if w.Code != http.StatusCreated {
		t.Fatalf("code: %d", w.Code)
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("content-type: %q", w.Header().Get("Content-Type"))
	}

	want, _ := json.Marshal(data)
	if string(w.Body.Bytes()) != string(want) {
		t.Fatalf("body: %q", w.Body.String())
	}
}

func TestRespondJSONError(t *testing.T) {
	w := httptest.NewRecorder()

	err := RespondJSON(w, http.StatusOK, func() {})
	if err == nil {
		t.Fatalf("expected error")
	}
	if w.Header().Get("Content-Type") != "" {
		t.Fatalf("content-type: %q", w.Header().Get("Content-Type"))
	}
	if w.Code != http.StatusOK {
		t.Fatalf("code: %d", w.Code)
	}
	if w.Body.Len() != 0 {
		t.Fatalf("body: %q", w.Body.String())
	}
}

func TestServerError(t *testing.T) {
	w := httptest.NewRecorder()
	ServerError(w)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("code: %d", w.Code)
	}
	if w.Body.String() != "Server encountered an error." {
		t.Fatalf("body: %q", w.Body.String())
	}
}

func TestBadRequest(t *testing.T) {
	w := httptest.NewRecorder()
	BadRequest(w, "x")

	if w.Code != http.StatusBadRequest {
		t.Fatalf("code: %d", w.Code)
	}
	if w.Body.String() != "x" {
		t.Fatalf("body: %q", w.Body.String())
	}
}
