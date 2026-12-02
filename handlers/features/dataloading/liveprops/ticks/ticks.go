package ticks

import (
	"context"
	"time"

	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/support/latency"
)

// Store ticks the counter 20 times after the response, so the page sees the events arrive over
// time.
func Store(r *web.Request) *web.Response {
	r.Background(func(ctx context.Context) error {
		for range 20 {
			if err := model.Create(ctx, &models.LiveTick{}); err != nil {
				return err
			}

			if err := event.Dispatch(ctx, events.CounterTicked{}); err != nil {
				return err
			}

			if err := latency.Simulate(ctx, 200*time.Millisecond); err != nil {
				return err
			}
		}

		return nil
	})

	return web.NoContent()
}
