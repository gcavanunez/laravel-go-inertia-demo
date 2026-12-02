package slowprogress

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/support/latency"
)

// Show takes two seconds, long enough for the progress bar to show.
func Show(r *web.Request) *web.Response {
	if err := latency.Simulate(r, 2*time.Second); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Features/Events/Progress")
}
