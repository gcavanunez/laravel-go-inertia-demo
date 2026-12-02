package links

import (
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Features/Navigation/Links", inertia.Props{
		"timestamp": date.Now(r).Format(time.DateTime),
	})
}

// Store answers the page's POST, PUT, PATCH, and DELETE links.
func Store(r *web.Request) *web.Response {
	inertia.Flash(r, "message", strings.ToUpper(r.Method)+" request received at "+date.Now(r).Format(time.TimeOnly))

	return web.Back()
}
