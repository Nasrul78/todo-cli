// Package store manages the local persistence of tasks.
package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/nasrul78/todo-cli/internal/todo"
)

const (
	dirName  = ".todo"
	fileName = "tasks.json"
)

// Store handles reading and writing tasks to the local filesystem.
type Store struct {
	path string
}

// New initializes a Store, creating the storage directory if it doesn't exist.
func New() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	dir := filepath.Join(home, dirName)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	return &Store{path: filepath.Join(dir, fileName)}, nil
}

// Load reads tasks from disk. Returns an empty slice if no file exists.
func (s *Store) Load() ([]todo.Todo, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []todo.Todo{}, nil
		}
		return nil, err
	}

	var todos []todo.Todo
	if err := json.Unmarshal(data, &todos); err != nil {
		return nil, err
	}

	return todos, nil
}

// Save persists tasks to disk in JSON format.
func (s *Store) Save(todos []todo.Todo) error {
	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0644)
}
