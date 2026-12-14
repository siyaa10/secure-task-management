package service

import (
	"context"
	"errors"

	"secure-task-management/ent"
	"secure-task-management/ent/task"
	"secure-task-management/internal/repository"
)

var (
	ErrTaskNotFound      = errors.New("task not found")
	ErrAccessDenied      = errors.New("access denied")
	ErrInvalidTaskStatus = errors.New("invalid task status")
	ErrInvalidTaskTitle  = errors.New("title is required")
)

type TaskService struct {
	repo *repository.TaskRepository
}

func NewTaskService(repo *repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

type TaskInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func (s *TaskService) Create(
	ctx context.Context,
	input TaskInput,
	userID int,
) (*ent.Task, error) {

	status := input.Status
	if status == "" {
		status = "Pending"
	}

	if !isValidTaskStatus(status) {
		return nil, ErrInvalidTaskStatus
	}

	return s.repo.Create(
		ctx,
		input.Title,
		input.Description,
		task.Status(status),
		userID,
	)
}

func (s *TaskService) GetAll(
	ctx context.Context,
	userID int,
	role string,
) ([]*ent.Task, error) {

	allTasks, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	if role == "admin" {
		return allTasks, nil
	}

	var ownTasks []*ent.Task

	for _, t := range allTasks {
		if t.Edges.Creator != nil && t.Edges.Creator.ID == userID {
			ownTasks = append(ownTasks, t)
		}
	}

	return ownTasks, nil
}

func (s *TaskService) GetByID(
	ctx context.Context,
	id int,
	userID int,
	role string,
) (*ent.Task, error) {

	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	if role != "admin" &&
		(t.Edges.Creator == nil || t.Edges.Creator.ID != userID) {
		return nil, ErrAccessDenied
	}

	return t, nil
}

func (s *TaskService) Update(
	ctx context.Context,
	id int,
	input TaskInput,
	userID int,
	role string,
) (*ent.Task, error) {

	_, err := s.GetByID(ctx, id, userID, role)
	if err != nil {
		return nil, err
	}

	if input.Title == "" {
		return nil, ErrInvalidTaskTitle
	}

	if !isValidTaskStatus(input.Status) {
		return nil, ErrInvalidTaskStatus
	}

	_, err = s.repo.Update(
		ctx,
		id,
		input.Title,
		input.Description,
		task.Status(input.Status),
	)
	if err != nil {
		return nil, err
	}

	return s.GetByID(ctx, id, userID, role)
}

func (s *TaskService) Delete(
	ctx context.Context,
	id int,
	userID int,
	role string,
) error {

	_, err := s.GetByID(ctx, id, userID, role)
	if err != nil {
		return err
	}

	return s.repo.Delete(ctx, id)
}

func isValidTaskStatus(status string) bool {
	return status == "Pending" ||
		status == "In Progress" ||
		status == "Completed"
}
