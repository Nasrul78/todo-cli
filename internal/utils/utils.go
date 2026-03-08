// Package utils provides shared CLI helper functions.
package utils

import (
	"github.com/nasrul78/todo-cli/internal/store"
	"github.com/nasrul78/todo-cli/internal/todo"
)

// LoadStore initialises the store and loads all todos.
func LoadStore() (*store.Store, []todo.Todo, error) {
	s, err := store.New()
	if err != nil {
		return nil, nil, err
	}

	todos, err := s.Load()
	if err != nil {
		return nil, nil, err
	}

	return s, todos, nil
}

// NextID returns the next available ID for a new todo.
func NextID(todos []todo.Todo) int {
	max := 0
	for _, t := range todos {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}

// FindByID returns the index and pointer to the todo with the given ID.
// Returns -1 and nil if not found.
func FindByID(todos []todo.Todo, id int) (int, *todo.Todo) {
	for i, t := range todos {
		if t.ID == id {
			return i, &todos[i]
		}
	}
	return -1, nil
}
