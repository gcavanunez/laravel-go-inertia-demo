package instantvisittarget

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

type Item struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Show takes a while, two seconds by default and five at most, so the instant visit's page shows
// before the server's props arrive.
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

	return inertia.Render("Features/Navigation/InstantVisitTarget", inertia.Props{
		"greeting":        "Hello from the server!",
		"serverTimestamp": date.Now(r).Format(time.DateTime),
		"items": []Item{
			{ID: 1, Name: "Server Item A"},
			{ID: 2, Name: "Server Item B"},
			{ID: 3, Name: "Server Item C"},
		},
	})
}
