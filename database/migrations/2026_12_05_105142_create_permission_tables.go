package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPermissionTables(ctx context.Context) error {
	err := schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "model_has_permissions", func(table *schema.Blueprint) {
		table.ForeignID("permission_id").Constrained().CascadeOnDelete()
		table.Morphs("model")

		table.Primary("permission_id", "model_type", "model_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "model_has_roles", func(table *schema.Blueprint) {
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.Morphs("model")

		table.Primary("role_id", "model_type", "model_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "role_has_permissions", func(table *schema.Blueprint) {
		table.ForeignID("permission_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()

		table.Primary("permission_id", "role_id")
	})
}
