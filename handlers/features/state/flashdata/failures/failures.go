package failures

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	inertia.Flash(r, "message", "Something went wrong!")
	inertia.Flash(r, "type", "error")

	return web.Back()
}
