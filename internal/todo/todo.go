// Package todo contains the core domain models for tasks.
package todo

import (
	"fmt"
	"strings"
	"time"
)

type Priority int
type Status int

const (
	PriorityHigh   Priority = 1
	PriorityMedium Priority = 2
	PriorityLow    Priority = 3
)

const (
	StatusToDo    Status = 0
	StatusOngoing Status = 1
	StatusDone    Status = 2
)

type Todo struct {
	ID        int        `json:"id"`
	Task      string     `json:"task"`
	Priority  Priority   `json:"priority"`
	Status    Status     `json:"status"`
	DueDate   *time.Time `json:"due_date"`
	CreatedAt time.Time  `json:"created_at"`
}

func New(id int, text string) *Todo {
	return &Todo{
		ID:        id,
		Task:      text,
		Priority:  PriorityMedium,
		Status:    StatusToDo,
		DueDate:   nil,
		CreatedAt: time.Now(),
	}
}

func (t *Todo) MarkToDo() {
	t.Status = StatusToDo
}

func (t *Todo) MarkOngoing() {
	t.Status = StatusOngoing
}

func (t *Todo) MarkDone() {
	t.Status = StatusDone
}

func (t *Todo) IsDone() bool {
	return t.Status == StatusDone
}

func (t *Todo) SetPriority(priority Priority) {
	t.Priority = priority
}

func (t *Todo) SetDueDate(dueDate *time.Time) {
	t.DueDate = dueDate
}

func (t *Todo) Edit(text string) {
	t.Task = text
}

func (p Priority) String() string {
	switch p {
	case PriorityHigh:
		return "high"
	case PriorityLow:
		return "low"
	default:
		return "medium"
	}
}

func ParsePriority(s string) (Priority, error) {
	switch strings.ToLower(s) {
	case "high", "h", "1":
		return PriorityHigh, nil
	case "medium", "m", "2":
		return PriorityMedium, nil
	case "low", "l", "3":
		return PriorityLow, nil
	default:
		return PriorityMedium, fmt.Errorf("invalid priority: %s", s)
	}
}

func (s Status) String() string {
	switch s {
	case StatusOngoing:
		return "ongoing"
	case StatusDone:
		return "done"
	default:
		return "todo"
	}
}

func ParseStatus(s string) (Status, error) {
	switch strings.ToLower(s) {
	case "todo", "t", "0":
		return StatusToDo, nil
	case "ongoing", "o", "progress", "1":
		return StatusOngoing, nil
	case "done", "d", "complete", "2":
		return StatusDone, nil
	default:
		return StatusToDo, fmt.Errorf("invalid status: %s (use todo, ongoing, or done)", s)
	}
}
