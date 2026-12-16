package task

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeRepo struct {
	tasks  map[int64]Task
	nextID int64
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{tasks: make(map[int64]Task), nextID: 1}
}

func (r *fakeRepo) Create(ctx context.Context, t Task) (Task, error) {
	t.ID = r.nextID
	r.nextID++
	r.tasks[t.ID] = t
	return t, nil
}

func (r *fakeRepo) List(ctx context.Context) ([]Task, error) {
	out := make([]Task, 0, len(r.tasks))
	for _, t := range r.tasks {
		out = append(out, t)
	}
	return out, nil
}

func (r *fakeRepo) GetByID(ctx context.Context, id int64) (Task, error) {
	t, ok := r.tasks[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	return t, nil
}

func (r *fakeRepo) Update(ctx context.Context, t Task) (Task, error) {
	if _, ok := r.tasks[t.ID]; !ok {
		return Task{}, ErrNotFound
	}
	r.tasks[t.ID] = t
	return t, nil
}

func (r *fakeRepo) Delete(ctx context.Context, id int64) error {
	if _, ok := r.tasks[id]; !ok {
		return ErrNotFound
	}
	delete(r.tasks, id)
	return nil
}

// --- тесты ---

func TestServiceCreate_DefaultsStatusToTodo(t *testing.T) {
	svc := NewTaskService(newFakeRepo())
	got, err := svc.Create(context.Background(), CreateTaskInput{Title: "  Test  "})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusTodo {
		t.Fatalf("status = %q, want todo", got.Status)
	}
	if got.Title != "Test" {
		t.Fatalf("title = %q, want trimmed", got.Title)
	}
}

func TestServiceCreate_EmptyTitle(t *testing.T) {
	svc := NewTaskService(newFakeRepo())
	_, err := svc.Create(context.Background(), CreateTaskInput{Title: "   "})
	if !errors.Is(err, ErrTitleRequired) {
		t.Fatalf("want ErrTitleRequired, got %v", err)
	}
}

func TestServiceGetByID_NotFound(t *testing.T) {
	svc := NewTaskService(newFakeRepo())
	_, err := svc.GetByID(context.Background(), 42)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestServiceGetByID_InvalidID(t *testing.T) {
	svc := NewTaskService(newFakeRepo())
	_, err := svc.GetByID(context.Background(), 0)
	if !errors.Is(err, ErrInvalidID) {
		t.Fatalf("want ErrInvalidID, got %v", err)
	}
}

func TestServiceUpdate_PreservesCreatedAt(t *testing.T) {
	ctx := context.Background()
	svc := NewTaskService(newFakeRepo())

	created, _ := svc.Create(ctx, CreateTaskInput{Title: "orig"})
	time.Sleep(10 * time.Millisecond)

	updated, err := svc.Update(ctx, created.ID, UpdateTaskInput{
		Title:  "new",
		Status: StatusDone,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("CreatedAt changed: %v -> %v", created.CreatedAt, updated.CreatedAt)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) {
		t.Fatalf("UpdatedAt not advanced")
	}
}

func TestServiceDelete_NotFound(t *testing.T) {
	svc := NewTaskService(newFakeRepo())
	err := svc.Delete(context.Background(), 999)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
