package service

import (
	"context"

	"github.com/emahes11011-code/taskmanager/internal/db"
	"github.com/emahes11011-code/taskmanager/internal/repository"
	"github.com/emahes11011-code/taskmanager/internal/worker"
)

type TaskService struct {
	repo repository.TaskRepository
	pool *worker.Pool
}

func NewTaskService(repo repository.TaskRepository, pool *worker.Pool) *TaskService {
	return &TaskService{repo: repo, pool: pool}
}

/*
	func (s *TaskService) CreateTask(ctx context.Context, title, description string) (db.Task, error) {
		return s.repo.Create(ctx, title, description)
	}
*/
func (s *TaskService) CreateTask(ctx context.Context, title, description string) (db.Task, error) {
	task, err := s.repo.Create(ctx, title, description)
	if err != nil {
		return db.Task{}, err
	}

	s.pool.Send(worker.Job{
		TaskID: task.ID,
		Title:  task.Title,
		Action: "created",
	})

	return task, nil
}

func (s *TaskService) GetTask(ctx context.Context, id int64) (db.Task, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *TaskService) ListTasks(ctx context.Context) ([]db.Task, error) {
	return s.repo.List(ctx)
}

/*
	func (s *TaskService) UpdateTask(ctx context.Context, id int64, title, description string, done bool) (db.Task, error) {
		return s.repo.Update(ctx, id, title, description, done)
	}
*/
func (s *TaskService) UpdateTask(ctx context.Context, id int64, title, description string, done bool) (db.Task, error) {
	task, err := s.repo.Update(ctx, id, title, description, done)
	if err != nil {
		return db.Task{}, err
	}

	s.pool.Send(worker.Job{
		TaskID: task.ID,
		Title:  task.Title,
		Action: "updated",
	})

	return task, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
