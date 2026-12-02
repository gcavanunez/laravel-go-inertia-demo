// Package latency slows down the demos that show off loading states.
package latency

import (
	"context"
	"math/rand/v2"
	"time"

	"go.laravel.com/task"

	"app/services"
)

// Simulate pauses for d, unless the demo's latency is turned off. It returns early with an error
// when ctx ends, such as when the visitor navigates away.
func Simulate(ctx context.Context, d time.Duration) error {
	if !services.From(ctx).Demo.Latency {
		return nil
	}

	return task.Sleep(ctx, d)
}

// Between pauses for a random duration from low to high.
func Between(ctx context.Context, low, high time.Duration) error {
	return Simulate(ctx, low+rand.N(high-low))
}
