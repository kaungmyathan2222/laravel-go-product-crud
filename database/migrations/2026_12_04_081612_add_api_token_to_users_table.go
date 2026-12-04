package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addApiTokenToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("api_token").Length(64).Nullable().Unique()
	})
}
