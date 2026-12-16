package task

import (
	"context"
	"fmt"
	"time"
)

type TaskService struct {
	repo TaskRepository
}

func NewTaskService(repo TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) Create(ctx context.Context, in CreateTaskInput) (Task, error) {
	if err := in.Validate(); err != nil {
		return Task{}, err
	}

	now := time.Now().UTC()
	t := Task{
		Title:       in.Title,
		Description: in.Description,
		Status:      in.Status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	created, err := s.repo.Create(ctx, t)
	if err != nil {
		return Task{}, fmt.Errorf("create task: %w", err)
	}
	return created, nil
}

func (s *TaskService) List(ctx context.Context) ([]Task, error) {
	tasks, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	return tasks, nil
}

func (s *TaskService) GetByID(ctx context.Context, id int64) (Task, error) {
	if id <= 0 {
		return Task{}, ErrInvalidID
	}

	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return Task{}, fmt.Errorf("get task: %w", err)
	}

	return t, nil
}

func (s *TaskService) Update(ctx context.Context, id int64, in UpdateTaskInput) (Task, error) {
	if id <= 0 {
		return Task{}, ErrInvalidID
	}

	if err := in.Validate(); err != nil {
		return Task{}, err
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return Task{}, ErrNotFound
	}

	existing.Title = in.Title
	existing.Description = in.Description
	existing.Status = in.Status
	existing.UpdatedAt = time.Now().UTC()

	updated, err := s.repo.Update(ctx, existing)
	if err != nil {
		return Task{}, fmt.Errorf("update task: %w", err)
	}

	return updated, nil
}

func (s *TaskService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidID
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	return nil
}
