package bootstrap

import (
	"errors"
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/actions"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/events"
	"app/handlers/features/dataloading/deferredprops"
	"app/jobs"
	"app/listeners"
	appmiddleware "app/middleware"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// The frontend reads these before the page renders, so they stay readable...
			m.Replace(middleware.EncryptCookies{Except: []string{"appearance", "sidebar_state"}})

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "ErrorPage",
			})

			m.Web.Append(appmiddleware.HandleAppearance{})
			m.Web.Append(appmiddleware.ThrottleRequests{})
		},
		Errors: web.Errors{
			Ignore:  ignoreError,
			Respond: finishError,
		},
		Views: resources.Views,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)

	props := inertia.Props{
		"name":        config.From(r).App.Name,
		"auth.user":   user,
		"sidebarOpen": r.CookieValue("sidebar_state") != "false",
		"queryMethod": services.From(r).Demo.QueryMethod,
		"status":      r.Session().Get("status"),
		"demoResetAt": nil,
	}

	// Live on every page, so an open page notices when the demo data is reset...
	if user != nil {
		props["demoResetAt"] = inertia.Lazy(actions.LastDemoReset).Live(events.DemoDataReset{})
	}

	return props, nil
}

// ignoreError keeps the deferred props demo's deliberately flaky report out of the logs.
func ignoreError(err error) bool {
	return errors.Is(err, deferredprops.ErrReportUnavailable)
}

// finishError sends an Inertia visit whose page expired back to its form with a notice, rather
// than showing the 419 page in a modal.
func finishError(r *web.Request, res *web.Response, err error) *web.Response {
	if res.Status == 419 && r.Header.Get("X-Inertia") != "" {
		return web.Back().
			WithStatus(http.StatusSeeOther).
			With("status", "The page expired. Please try again.")
	}

	return res
}
