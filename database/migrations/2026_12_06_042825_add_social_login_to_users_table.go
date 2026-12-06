package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addSocialLoginToUsersTable records which provider account belongs to each user. The password stays
// required: someone who signs up through a provider gets an unusable random one, and can set a real one
// with a password reset.
func addSocialLoginToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("provider").Nullable()
		table.String("provider_id").Nullable()

		table.Unique("provider", "provider_id")
	})
}
