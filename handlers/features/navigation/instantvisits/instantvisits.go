package instantvisits

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Features/Navigation/InstantVisits", inertia.Props{
		"sourceTimestamp": date.Now(r).Format(time.DateTime),
		"message":         "This is the source page.",
	})
}
