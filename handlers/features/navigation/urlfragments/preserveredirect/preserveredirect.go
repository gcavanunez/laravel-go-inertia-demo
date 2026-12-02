package preserveredirect

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// Show redirects while keeping the fragment of the URL the browser visited.
func Show(r *web.Request) *web.Response {
	inertia.PreserveFragment(r)

	return web.Redirect("/features/navigation/url-fragments/preserve-target")
}
