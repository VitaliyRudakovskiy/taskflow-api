package sqlite

import (
	"context"
	"errors"
	"taskflow-api/internal/task"
	"testing"
	"time"
)

func newTestRepo(t *testing.T) *TaskRepository {
	t.Helper()
	ctx := context.Background()

	db, err := Open(ctx) // использует tasks.db — для теста это плохо
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	return NewTaskRepository(db)
}

func TestTaskRepositoryCRUD(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	// Create
	created, err := repo.Create(ctx, task.Task{
		Title: "Test", Description: "desc",
		Status: task.StatusTodo, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 {
		t.Fatal("expected non-zero ID")
	}

	// GetByID
	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Test" {
		t.Fatalf("got title %q", got.Title)
	}

	// Update
	got.Title = "Updated"
	got.UpdatedAt = now.Add(time.Minute)
	updated, err := repo.Update(ctx, got)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != "Updated" {
		t.Fatalf("got title %q", updated.Title)
	}

	// Delete
	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}

	// GetByID после удаления → ErrNotFound
	_, err = repo.GetByID(ctx, created.ID)
	if !errors.Is(err, task.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
