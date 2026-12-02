package slowasyncrequests

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/support/latency"
)

type Delay struct {
	Delay *int `json:"delay"`
}

// Show takes as many seconds as the delay asks for, two by default and five at most.
func Show(r *web.Request) *web.Response {
	delay, err := r.Query[Delay]()
	if err != nil {
		return web.Fail(err)
	}

	seconds := 2
	if delay.Delay != nil {
		seconds = min(max(*delay.Delay, 0), 5)
	}

	if err := latency.Simulate(r, time.Duration(seconds)*time.Second); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Features/Navigation/AsyncRequests", inertia.Props{
		"timestamp": date.Now(r).Format(time.DateTime),
	})
}
