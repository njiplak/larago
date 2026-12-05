package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSoftDeletesToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.SoftDeletes()
	})
}
