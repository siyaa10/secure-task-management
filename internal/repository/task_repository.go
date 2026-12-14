package repository

import (
	"context"

	"secure-task-management/ent"
	"secure-task-management/ent/task"
)

type TaskRepository struct {
	client *ent.Client
}

func NewTaskRepository(client *ent.Client) *TaskRepository {
	return &TaskRepository{
		client: client,
	}
}

func (r *TaskRepository) Create(
	ctx context.Context,
	title string,
	description string,
	status task.Status,
	userID int,
) (*ent.Task, error) {
	return r.client.Task.Create().
		SetTitle(title).
		SetDescription(description).
		SetStatus(status).
		SetCreatorID(userID).
		Save(ctx)
}

func (r *TaskRepository) GetAll(
	ctx context.Context,
) ([]*ent.Task, error) {
	return r.client.Task.Query().
		WithCreator().
		All(ctx)
}

func (r *TaskRepository) GetByID(
	ctx context.Context,
	id int,
) (*ent.Task, error) {
	return r.client.Task.Query().
		Where(task.IDEQ(id)).
		WithCreator().
		Only(ctx)
}

func (r *TaskRepository) Update(
	ctx context.Context,
	id int,
	title string,
	description string,
	status task.Status,
) (*ent.Task, error) {
	return r.client.Task.UpdateOneID(id).
		SetTitle(title).
		SetDescription(description).
		SetStatus(status).
		Save(ctx)
}

func (r *TaskRepository) Delete(
	ctx context.Context,
	id int,
) error {
	return r.client.Task.DeleteOneID(id).Exec(ctx)
}
