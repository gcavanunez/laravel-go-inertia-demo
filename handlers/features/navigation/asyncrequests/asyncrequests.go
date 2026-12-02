package asyncrequests

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/support/latency"
)

// Show takes a second on Inertia visits, so the page can show requests running side by side.
func Show(r *web.Request) *web.Response {
	if r.Header.Get("X-Inertia") != "" {
		if err := latency.Simulate(r, time.Second); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Features/Navigation/AsyncRequests", inertia.Props{
		"timestamp": date.Now(r).Format(time.DateTime),
	})
}
