package warnings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	inertia.Flash(r, "message", "Please check your input.")
	inertia.Flash(r, "type", "warning")

	return web.Back()
}
