package httpexceptions

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// Show fails with the status the page asks for. The page renders 403, 404, and 500 errors with
// its ErrorPage component, while the unhandled 418 reaches the browser as a plain page.
func Show(r *web.Request) *web.Response {
	switch r.PathValue("status") {
	case "403":
		return web.Abortf(http.StatusForbidden, "Forbidden")
	case "404":
		return web.Abort(http.StatusNotFound)
	case "500":
		return web.Fail(ErrServer)
	}

	return web.HTML(teapot).WithStatus(http.StatusTeapot)
}

// ErrServer is the demo's server failure. It renders the ErrorPage component itself, since in
// debug mode other server failures show the debug page instead.
var ErrServer = serverError{}

type serverError struct{}

func (serverError) Error() string   { return "Server Error" }
func (serverError) StatusCode() int { return http.StatusInternalServerError }

func (serverError) Respond(r *web.Request) *web.Response {
	return inertia.Render("ErrorPage", inertia.Props{
		"error": map[string]any{"status": http.StatusInternalServerError, "message": "Server Error"},
	}).WithStatus(http.StatusInternalServerError)
}

const teapot = `<!DOCTYPE html><html><head><title>418 I'm a teapot</title></head>` +
	`<body style="font-family: sans-serif; display: grid; place-items: center; min-height: 100vh; margin: 0">` +
	`<p>418 | I'm a teapot</p></body></html>`
