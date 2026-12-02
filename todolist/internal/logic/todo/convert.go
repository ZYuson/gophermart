package todo

import (
	"time"

	"todolist/internal/apperr"
	"todolist/internal/model"
	"todolist/internal/types"
)

func toItem(t model.Todo) types.TodoItem {
	item := types.TodoItem{
		ID:        t.ID,
		Title:     t.Title,
		Content:   t.Content,
		Completed: t.Completed,
		CreatedAt: t.CreatedAt.Format(time.RFC3339),
		UpdatedAt: t.UpdatedAt.Format(time.RFC3339),
	}
	if t.DueAt != nil {
		item.DueAt = t.DueAt.Format(time.RFC3339)
	}
	return item
}

func parseDueAt(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil, apperr.BadRequest("due_at 需要 RFC3339 格式，例如 2026-11-01T18:00:00+08:00")
	}
	return &t, nil
}
