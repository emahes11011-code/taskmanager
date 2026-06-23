package repository

import (
	"context"

	"github.com/emahes11011-code/taskmanager/internal/db"
)

type TaskRepository interface {
	Create(ctx context.Context, title, description string) (db.Task, error)
	GetByID(ctx context.Context, id int64) (db.Task, error)
	List(ctx context.Context) ([]db.Task, error)
	Update(ctx context.Context, id int64, title, description string, done bool) (db.Task, error)
	Delete(ctx context.Context, id int64) error
}

type taskRepository struct {
	queries *db.Queries
}

func NewTaskRepository(queries *db.Queries) TaskRepository {
	return &taskRepository{queries: queries}
}

func (r *taskRepository) Create(ctx context.Context, title, description string) (db.Task, error) {
	return r.queries.CreateTask(ctx, db.CreateTaskParams{
		Title:       title,
		Description: description,
	})
}

func (r *taskRepository) GetByID(ctx context.Context, id int64) (db.Task, error) {
	return r.queries.GetTask(ctx, id)
}

func (r *taskRepository) List(ctx context.Context) ([]db.Task, error) {
	return r.queries.ListTasks(ctx)
}

func (r *taskRepository) Update(ctx context.Context, id int64, title, description string, done bool) (db.Task, error) {
	return r.queries.UpdateTask(ctx, db.UpdateTaskParams{
		ID:          id,
		Title:       title,
		Description: description,
		Done:        done,
	})
}

func (r *taskRepository) Delete(ctx context.Context, id int64) error {
	return r.queries.DeleteTask(ctx, id)
}
