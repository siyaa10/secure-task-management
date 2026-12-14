package database

import (
	"context"

	"secure-task-management/ent"
)

func Migrate(ctx context.Context, client *ent.Client) error {
	return client.Schema.Create(ctx)
}
