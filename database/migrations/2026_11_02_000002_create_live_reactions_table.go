package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLiveReactionsTable(ctx context.Context) error {
	return schema.Create(ctx, "live_reactions", func(table *schema.Blueprint) {
		table.ID()
		table.String("visitor")
		table.String("reaction")
		table.Timestamps()
	})
}
