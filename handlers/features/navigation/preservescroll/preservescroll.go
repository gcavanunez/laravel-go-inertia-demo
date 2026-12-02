package preservescroll

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Features/Navigation/PreserveScroll", inertia.Props{
		"timestamp": date.Now(r).Format(time.DateTime),
	})
}
