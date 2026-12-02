package preservestate

import (
	"math/rand/v2"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Features/Navigation/PreserveState", inertia.Props{
		"serverCounter": rand.IntN(1000) + 1,
		"timestamp":     date.Now(r).Format(time.DateTime),
	})
}
