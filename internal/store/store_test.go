package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nasrul78/todo-cli/internal/todo"
)

// newTestStore creates a store pointing to a temp dir for isolated tests
func newTestStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	return &Store{path: filepath.Join(dir, "tasks.json")}
}

func TestSaveAndLoad(t *testing.T) {
	s := newTestStore(t)

	todos := []todo.Todo{
		*todo.New(1, "task one"),
		*todo.New(2, "task two"),
	}

	if err := s.Save(todos); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := s.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if len(loaded) != 2 {
		t.Errorf("expected 2 todos, got %d", len(loaded))
	}
	if loaded[0].Task != "task one" {
		t.Errorf("expected 'task one', got %s", loaded[0].Task)
	}
	if loaded[1].Task != "task two" {
		t.Errorf("expected 'task two', got %s", loaded[1].Task)
	}
}

func TestLoadMissingFile(t *testing.T) {
	s := newTestStore(t)

	// file doesn't exist yet, should return empty slice, not error
	todos, err := s.Load()
	if err != nil {
		t.Fatalf("expected no error on missing file, got %v", err)
	}
	if len(todos) != 0 {
		t.Errorf("expected empty slice, got %d items", len(todos))
	}
}

func TestLoadCorruptJSON(t *testing.T) {
	s := newTestStore(t)

	if err := os.WriteFile(s.path, []byte("not valid json{{{{"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := s.Load()
	if err == nil {
		t.Error("expected error on corrupt JSON, got nil")
	}
}

func TestSaveEmptySlice(t *testing.T) {
	s := newTestStore(t)

	if err := s.Save([]todo.Todo{}); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := s.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(loaded) != 0 {
		t.Errorf("expected empty slice, got %d items", len(loaded))
	}
}

func TestSavePreservesAllFields(t *testing.T) {
	s := newTestStore(t)

	date := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	task := todo.New(1, "full task")
	task.MarkOngoing()
	task.SetPriority(todo.PriorityHigh)
	task.SetDueDate(&date)

	if err := s.Save([]todo.Todo{*task}); err != nil {
		t.Fatal(err)
	}

	loaded, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}

	got := loaded[0]
	if got.Status != todo.StatusOngoing {
		t.Errorf("expected ongoing, got %s", got.Status)
	}
	if got.Priority != todo.PriorityHigh {
		t.Errorf("expected high priority, got %s", got.Priority)
	}
	if got.DueDate == nil || !got.DueDate.Equal(date) {
		t.Errorf("expected due date %v, got %v", date, got.DueDate)
	}
}

func TestNextID(t *testing.T) {
	s := newTestStore(t)

	// empty list starts at 1
	todos := []todo.Todo{}
	if id := s.NextID(todos); id != 1 {
		t.Errorf("expected 1, got %d", id)
	}

	// picks max + 1, not len + 1
	todos = []todo.Todo{
		*todo.New(1, "a"),
		*todo.New(5, "b"), // gap in IDs
		*todo.New(3, "c"),
	}
	if id := s.NextID(todos); id != 6 {
		t.Errorf("expected 6, got %d", id)
	}
}

func TestFindByID(t *testing.T) {
	s := newTestStore(t)

	todos := []todo.Todo{
		*todo.New(1, "first"),
		*todo.New(2, "second"),
		*todo.New(3, "third"),
	}

	// found
	i, task := s.FindByID(todos, 2)
	if i != 1 {
		t.Errorf("expected index 1, got %d", i)
	}
	if task == nil || task.Task != "second" {
		t.Errorf("expected 'second', got %v", task)
	}

	// not found
	i, task = s.FindByID(todos, 99)
	if i != -1 {
		t.Errorf("expected index -1, got %d", i)
	}
	if task != nil {
		t.Errorf("expected nil, got %v", task)
	}

	// empty list
	i, task = s.FindByID([]todo.Todo{}, 1)
	if i != -1 || task != nil {
		t.Errorf("expected -1/nil on empty list, got %d/%v", i, task)
	}
}

func TestOverwriteSave(t *testing.T) {
	s := newTestStore(t)

	// save first batch
	if err := s.Save([]todo.Todo{*todo.New(1, "old")}); err != nil {
		t.Fatal(err)
	}

	// overwrite with new batch
	if err := s.Save([]todo.Todo{*todo.New(1, "new"), *todo.New(2, "newer")}); err != nil {
		t.Fatal(err)
	}

	loaded, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 2 {
		t.Errorf("expected 2, got %d", len(loaded))
	}
	if loaded[0].Task != "new" {
		t.Errorf("expected 'new', got %s", loaded[0].Task)
	}
}
