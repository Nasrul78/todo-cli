package todo

import (
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	task := New(1, "test task")

	if task.ID != 1 {
		t.Errorf("expected ID 1, got %d", task.ID)
	}
	if task.Task != "test task" {
		t.Errorf("expected text 'test task', got %s", task.Task)
	}
	if task.Status != StatusToDo {
		t.Errorf("expected status todo, got %s", task.Status)
	}
	if task.Priority != PriorityMedium {
		t.Errorf("expected priority medium, got %s", task.Priority)
	}
	if task.DueDate != nil {
		t.Errorf("expected no due date, got %v", task.DueDate)
	}
}

func TestStatusTransitions(t *testing.T) {
	task := New(1, "task")

	// todo -> ongoing
	task.MarkOngoing()
	if task.Status != StatusOngoing {
		t.Errorf("expected ongoing, got %s", task.Status)
	}

	// ongoing -> done
	task.MarkDone()
	if task.Status != StatusDone {
		t.Errorf("expected done, got %s", task.Status)
	}
	if !task.IsDone() {
		t.Error("expected IsDone() to return true")
	}

	// done -> todo
	task.MarkToDo()
	if task.Status != StatusToDo {
		t.Errorf("expected todo, got %s", task.Status)
	}
	if task.IsDone() {
		t.Error("expected IsDone() to return false")
	}

	// todo -> done directly
	task.MarkDone()
	if task.Status != StatusDone {
		t.Errorf("expected done, got %s", task.Status)
	}
}

func TestStatusString(t *testing.T) {
	cases := []struct {
		status   Status
		expected string
	}{
		{StatusToDo, "todo"},
		{StatusOngoing, "ongoing"},
		{StatusDone, "done"},
		{Status(99), "todo"}, // unknown falls back to todo
	}

	for _, c := range cases {
		if c.status.String() != c.expected {
			t.Errorf("expected %s, got %s", c.expected, c.status.String())
		}
	}
}

func TestPriorityString(t *testing.T) {
	cases := []struct {
		priority Priority
		expected string
	}{
		{PriorityHigh, "high"},
		{PriorityMedium, "medium"},
		{PriorityLow, "low"},
		{Priority(99), "medium"}, // unknown falls back to medium
	}

	for _, c := range cases {
		if c.priority.String() != c.expected {
			t.Errorf("expected %s, got %s", c.expected, c.priority.String())
		}
	}
}

func TestSetPriority(t *testing.T) {
	task := New(1, "task")

	task.SetPriority(PriorityHigh)
	if task.Priority != PriorityHigh {
		t.Errorf("expected high priority, got %s", task.Priority)
	}

	task.SetPriority(PriorityLow)
	if task.Priority != PriorityLow {
		t.Errorf("expected low priority, got %s", task.Priority)
	}
}

func TestSetDueDate(t *testing.T) {
	task := New(1, "task")

	date := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	task.SetDueDate(&date)

	if task.DueDate == nil {
		t.Fatal("expected due date, got nil")
	}
	if !task.DueDate.Equal(date) {
		t.Errorf("expected %v, got %v", date, task.DueDate)
	}

	// overwrite due date
	newDate := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	task.SetDueDate(&newDate)
	if !task.DueDate.Equal(newDate) {
		t.Errorf("expected updated due date %v, got %v", newDate, task.DueDate)
	}
}

func TestEdit(t *testing.T) {
	task := New(1, "original text")

	task.Edit("updated text")
	if task.Task != "updated text" {
		t.Errorf("expected 'updated text', got %s", task.Task)
	}

	// edit to empty string
	task.Edit("")
	if task.Task != "" {
		t.Errorf("expected empty string, got %s", task.Task)
	}
}
