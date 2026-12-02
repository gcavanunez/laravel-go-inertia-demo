package external

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// Store sends the browser to another site, which an Inertia visit can't follow as a redirect.
func Store(r *web.Request) *web.Response {
	return inertia.Location("https://cloud.laravel.com")
}
