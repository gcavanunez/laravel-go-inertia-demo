package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createContactsTable(ctx context.Context) error {
	return schema.Create(ctx, "contacts", func(table *schema.Blueprint) {
		table.ID()
		table.String("first_name")
		table.String("last_name")
		table.String("email").Nullable()
		table.String("phone").Nullable()
		table.ForeignID("organization_id").Nullable().Constrained().NullOnDelete()
		table.Boolean("is_favorite").Default(false)
		table.Timestamps()
	})
}
