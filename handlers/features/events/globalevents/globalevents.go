package globalevents

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	inertia.Flash(r, "message", "Action completed successfully!")

	return web.Back()
}
