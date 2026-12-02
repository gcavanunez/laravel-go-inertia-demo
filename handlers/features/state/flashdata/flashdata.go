package flashdata

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// Store flashes a message, which the page receives once in its flash data rather than its props,
// so it doesn't come back with the browser's back button.
func Store(r *web.Request) *web.Response {
	inertia.Flash(r, "message", "This is a flash message from the server!")
	inertia.Flash(r, "type", "success")

	return web.Back()
}
