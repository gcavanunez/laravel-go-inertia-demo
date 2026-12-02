package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions"
)

// DemoReset replaces the demo data, keeping the demo user signed in. Unlike migrate:fresh, it
// leaves the shared login and every session alone.
type DemoReset struct{}

func (*DemoReset) Name() string { return "demo:reset" }
func (*DemoReset) Description() string {
	return "Replace the demo data, keeping the demo user signed in"
}

func (*DemoReset) Run(ctx context.Context, c *console.Console) error {
	if err := actions.ResetDemo(ctx); err != nil {
		return err
	}

	c.Line("The demo data was reset.")

	return nil
}
