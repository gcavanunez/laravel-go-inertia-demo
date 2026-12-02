package deploys

import (
	"net/http"

	"go.laravel.com/web"
)

// NewVersion is the asset version a fake deploy reports, which no browser has loaded.
const NewVersion = "new-asset-version-hash"

// Show fakes a deploy by answering as Inertia does when the assets change under an open page: a
// 409 location visit carrying the new version. Laravel checks the version before the handler
// runs, so the handler answers that way itself.
func Show(r *web.Request) *web.Response {
	if r.Header.Get("X-Inertia") == "" {
		return web.Back()
	}

	return web.NoContent().
		WithStatus(http.StatusConflict).
		WithHeader("X-Inertia-Location", r.FullURL()).
		WithHeader("X-Inertia-Version", NewVersion)
}
