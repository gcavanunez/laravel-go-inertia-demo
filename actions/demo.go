package actions

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/database/seeders"
	"app/events"
	"app/models"
)

// ResetDemo replaces the demo data without touching the shared login or anyone's session, then
// tells every open page.
func ResetDemo(ctx context.Context) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		for _, table := range []string{"notes", "contacts", "organizations", "live_votes", "live_reactions", "live_ticks"} {
			if _, err := db.Table(table).Delete(ctx); err != nil {
				return err
			}
		}

		if _, err := model.Query[models.User]().WhereNe("email", seeders.Email).Delete(ctx); err != nil {
			return err
		}

		return seeders.Demo(ctx)
	})
	if err != nil {
		return err
	}

	resetAt, err := LastDemoReset(ctx)
	if err != nil {
		return err
	}

	return event.Dispatch(ctx, events.DemoDataReset{ResetAt: resetAt})
}

// LastDemoReset reports when the demo data was last replaced. Only a reset creates
// organizations, so the oldest one marks it.
func LastDemoReset(ctx context.Context) (*time.Time, error) {
	return model.Query[models.Organization]().Min[*time.Time](ctx, "created_at")
}
