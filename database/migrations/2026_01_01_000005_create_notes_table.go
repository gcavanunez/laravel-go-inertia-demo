package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotesTable(ctx context.Context) error {
	return schema.Create(ctx, "notes", func(table *schema.Blueprint) {
		table.ID()
		table.Text("body")
		table.ForeignID("contact_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamps()
	})
}
