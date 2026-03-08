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

type Store struct {
	path string
}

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

func (s *Store) Save(todos []todo.Todo) error {
	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0644)
}

func (s *Store) NextID(todos []todo.Todo) int {
	max := 0
	for _, t := range todos {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}

func (s *Store) FindByID(todos []todo.Todo, id int) (int, *todo.Todo) {
	for i, t := range todos {
		if t.ID == id {
			return i, &todos[i]
		}
	}
	return -1, nil
}
