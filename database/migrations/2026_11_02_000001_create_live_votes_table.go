package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLiveVotesTable(ctx context.Context) error {
	return schema.Create(ctx, "live_votes", func(table *schema.Blueprint) {
		table.ID()
		table.String("visitor").Unique()
		table.String("framework")
		table.Timestamps()
	})
}
