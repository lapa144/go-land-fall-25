package models

import "testing"

func TestTodoMarks(t *testing.T) {
	td := &Todo{}
	if td.Finished {
		t.Fatalf("finished should be false")
	}

	td.MarkFinished()

	if !td.Finished {
		t.Fatalf("finished should be true")
	}

	td.MarkUnfinished()

	if td.Finished {
		t.Fatalf("finished should be false")
	}
}

func TestInMemoryStorageFlow(t *testing.T) {
	s := NewInMemoryStorage()

	a, err := s.AddTodo("A", "a")
	if err != nil {
		t.Fatalf("add: %v", err)
	}

	if a.ID != 0 {
		t.Fatalf("id: %d", a.ID)
	}

	if a.Finished {
		t.Fatalf("finished should be false")
	}

	b, err := s.AddTodo("B", "b")
	if err != nil {
		t.Fatalf("add: %v", err)
	}

	if b.ID != 1 {
		t.Fatalf("id: %d", b.ID)
	}

	got, err := s.GetTodo(0)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if got.Title != "A" || got.Content != "a" {
		t.Fatalf("todo: %+v", got)
	}

	all, err := s.GetAll()
	if err != nil {
		t.Fatalf("all: %v", err)
	}

	if len(all) != 2 {
		t.Fatalf("len: %d", len(all))
	}

	finishErr := s.FinishTodo(0)
	if finishErr != nil {
		t.Fatalf("finish: %v", finishErr)
	}

	got, err = s.GetTodo(0)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if !got.Finished {
		t.Fatalf("finished should be true")
	}
}

func TestInMemoryStorageNotFound(t *testing.T) {
	s := NewInMemoryStorage()

	if _, err := s.GetTodo(123); err == nil {
		t.Fatalf("expected error")
	}

	if err := s.FinishTodo(123); err == nil {
		t.Fatalf("expected error")
	}
}
