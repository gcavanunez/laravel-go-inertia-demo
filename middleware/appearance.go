package middleware

import (
	"cmp"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// HandleAppearance gives the root view the visitor's color theme, so the first paint matches it.
type HandleAppearance struct{}

func (HandleAppearance) Handle(r *web.Request, next web.Next) *web.Response {
	inertia.ViewData(r, "appearance", cmp.Or(r.CookieValue("appearance"), "system"))

	return next(r)
}
