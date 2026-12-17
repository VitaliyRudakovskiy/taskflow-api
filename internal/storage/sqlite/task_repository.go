package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"taskflow-api/internal/task"
	"time"
)

// blank-identificator
// если репозиторий не реализует все методы, компилятор словит это
var _ task.TaskRepository = (*TaskRepository)(nil)

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(ctx context.Context, t task.Task) (task.Task, error) {
	const q = `INSERT INTO tasks(title, description, status, created_at, updated_at)
						 VALUES (?, ?, ?, ?, ?)`

	res, err := r.db.ExecContext(ctx, q, t.Title, t.Description, t.Status, t.CreatedAt.UTC().Format(time.RFC3339Nano), t.UpdatedAt.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return task.Task{}, fmt.Errorf("insert task: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return task.Task{}, fmt.Errorf("last insert id: %w", err)
	}

	t.ID = id
	return t, nil
}

func (r *TaskRepository) List(ctx context.Context) ([]task.Task, error) {
	q := `SELECT id, title, description, status, created_at, updated_at
	  		FROM tasks ORDER BY created_at DESC, id DESC`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]task.Task, 0)
	for rows.Next() {
		var t task.Task
		var createdAt, updatedAt string

		err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &createdAt, &updatedAt)
		if err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}

		created, err := time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			return nil, fmt.Errorf("parse created_at: %w", err)
		}

		updated, err := time.Parse(time.RFC3339Nano, updatedAt)
		if err != nil {
			return nil, fmt.Errorf("parse updated_at: %w", err)
		}

		t.CreatedAt = created
		t.UpdatedAt = updated
		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}

	return tasks, nil
}

func (r *TaskRepository) GetByID(ctx context.Context, id int64) (task.Task, error) {
	q := `SELECT id, title, description, status, created_at, updated_at
				FROM tasks WHERE id = ?`

	var t task.Task
	var createdAt, updatedAt string

	err := r.db.QueryRowContext(ctx, q, id).Scan(&t.ID, &t.Title, &t.Description, &t.Status, &createdAt, &updatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return task.Task{}, task.ErrNotFound
	}
	if err != nil {
		return task.Task{}, fmt.Errorf("get task by id: %w", err)
	}

	created, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return task.Task{}, fmt.Errorf("parse created_at: %w", err)
	}

	updated, err := time.Parse(time.RFC3339Nano, updatedAt)
	if err != nil {
		return task.Task{}, fmt.Errorf("parse updated_at: %w", err)
	}

	t.CreatedAt = created
	t.UpdatedAt = updated
	return t, nil
}

func (r *TaskRepository) Update(ctx context.Context, t task.Task) (task.Task, error) {
	q := `UPDATE tasks SET title = ?, description = ?, status = ?, updated_at = ?
				WHERE id = ?`

	res, err := r.db.ExecContext(ctx, q, t.Title, t.Description, t.Status, t.UpdatedAt.UTC().Format(time.RFC3339Nano), t.ID)
	if err != nil {
		return task.Task{}, fmt.Errorf("update task: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return task.Task{}, fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return task.Task{}, task.ErrNotFound
	}

	return r.GetByID(ctx, t.ID)
}

func (r *TaskRepository) Delete(ctx context.Context, id int64) error {
	q := "DELETE FROM tasks WHERE id = ?"

	res, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return task.ErrNotFound
	}

	return nil
}
