package redirecthash

import "go.laravel.com/web"

// Show redirects to a URL with a fragment, which Inertia's client scrolls to.
func Show(r *web.Request) *web.Response {
	return web.Redirect("/features/navigation/url-fragments#server-section")
}
