package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLiveTicksTable(ctx context.Context) error {
	return schema.Create(ctx, "live_ticks", func(table *schema.Blueprint) {
		table.ID()
		table.Timestamps()
	})
}
