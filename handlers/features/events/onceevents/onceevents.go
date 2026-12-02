package onceevents

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	inertia.Flash(r, "message", "One-shot action fired!")

	return web.Back()
}
