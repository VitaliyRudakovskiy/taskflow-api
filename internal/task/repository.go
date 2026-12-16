package task

import "context"

type TaskRepository interface {
	Create(ctx context.Context, task Task) (Task, error)
	List(ctx context.Context) ([]Task, error)
	GetByID(ctx context.Context, id int64) (Task, error)
	Update(ctx context.Context, task Task) (Task, error)
	Delete(ctx context.Context, id int64) error
}
