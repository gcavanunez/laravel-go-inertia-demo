package toroute

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	inertia.Flash(r, "message", "Redirected via web.RedirectRoute()")

	return web.RedirectRoute("features.navigation.redirects")
}
