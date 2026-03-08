package utils

import (
	"testing"

	"github.com/nasrul78/todo-cli/internal/todo"
)

func TestNextID(t *testing.T) {
	// empty list starts at 1
	todos := []todo.Todo{}
	if id := NextID(todos); id != 1 {
		t.Errorf("expected 1, got %d", id)
	}

	// picks max + 1, not len + 1
	todos = []todo.Todo{
		*todo.New(1, "a"),
		*todo.New(5, "b"), // gap in IDs
		*todo.New(3, "c"),
	}
	if id := NextID(todos); id != 6 {
		t.Errorf("expected 6, got %d", id)
	}
}

func TestFindByID(t *testing.T) {
	todos := []todo.Todo{
		*todo.New(1, "first"),
		*todo.New(2, "second"),
		*todo.New(3, "third"),
	}

	// found
	i, task := FindByID(todos, 2)
	if i != 1 {
		t.Errorf("expected index 1, got %d", i)
	}
	if task == nil || task.Task != "second" {
		t.Errorf("expected 'second', got %v", task)
	}

	// not found
	i, task = FindByID(todos, 99)
	if i != -1 {
		t.Errorf("expected index -1, got %d", i)
	}
	if task != nil {
		t.Errorf("expected nil, got %v", task)
	}

	// empty list
	i, task = FindByID([]todo.Todo{}, 1)
	if i != -1 || task != nil {
		t.Errorf("expected -1/nil on empty list, got %d/%v", i, task)
	}
}
