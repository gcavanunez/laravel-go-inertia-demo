package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/contacts"
	"app/handlers/contacts/favorite"
	"app/handlers/contacts/notes"
	"app/handlers/dashboard"
	"app/handlers/features/dataloading/bigintegers"
	"app/handlers/features/dataloading/deferredprops"
	"app/handlers/features/dataloading/infinitescroll"
	"app/handlers/features/dataloading/liveprops"
	"app/handlers/features/dataloading/liveprops/reactions"
	"app/handlers/features/dataloading/liveprops/ticks"
	"app/handlers/features/dataloading/liveprops/votes"
	"app/handlers/features/dataloading/onceprops"
	"app/handlers/features/dataloading/optionalprops"
	"app/handlers/features/dataloading/partialreloads"
	"app/handlers/features/dataloading/polling"
	"app/handlers/features/dataloading/propmerging"
	"app/handlers/features/dataloading/whenvisible"
	"app/handlers/features/errors/httpexceptions"
	"app/handlers/features/events/deploys"
	"app/handlers/features/events/globalevents"
	"app/handlers/features/events/onceevents"
	"app/handlers/features/events/slowprogress"
	"app/handlers/features/events/visitcallbacks"
	"app/handlers/features/forms/dottedkeys"
	"app/handlers/features/forms/fileuploads"
	"app/handlers/features/forms/formcomponent"
	"app/handlers/features/forms/formvalidation"
	"app/handlers/features/forms/optimistictoggles"
	"app/handlers/features/forms/optimisticupdates"
	"app/handlers/features/forms/precognition"
	"app/handlers/features/forms/secondaryvalidation"
	"app/handlers/features/forms/useform"
	"app/handlers/features/forms/wayfinder"
	"app/handlers/features/http/usehttp"
	"app/handlers/features/navigation/asyncrequests"
	"app/handlers/features/navigation/historymanagement"
	"app/handlers/features/navigation/instantvisits"
	"app/handlers/features/navigation/instantvisittarget"
	"app/handlers/features/navigation/links"
	"app/handlers/features/navigation/manualvisits"
	"app/handlers/features/navigation/preservescroll"
	"app/handlers/features/navigation/preservestate"
	"app/handlers/features/navigation/queryvisits"
	"app/handlers/features/navigation/redirects"
	"app/handlers/features/navigation/redirects/back"
	"app/handlers/features/navigation/redirects/external"
	"app/handlers/features/navigation/redirects/toroute"
	"app/handlers/features/navigation/scrollmanagement"
	"app/handlers/features/navigation/slowasyncrequests"
	"app/handlers/features/navigation/urlfragments"
	"app/handlers/features/navigation/urlfragments/preserveredirect"
	"app/handlers/features/navigation/urlfragments/preservetarget"
	"app/handlers/features/navigation/urlfragments/redirecthash"
	"app/handlers/features/state/flashdata"
	"app/handlers/features/state/flashdata/failures"
	"app/handlers/features/state/flashdata/warnings"
	"app/handlers/organizations"
	"app/handlers/sessions"
	"app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/login").Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Post("/logout", sessions.Destroy).Middleware(auth.Authenticate{}).Name("logout")

	route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Resource("contacts", routing.Resource{
			Index:   contacts.Index,
			Create:  contacts.Create,
			Store:   contacts.Store,
			Show:    contacts.Show,
			Edit:    contacts.Edit,
			Update:  contacts.Update,
			Destroy: contacts.Destroy,
		})
		route.Post("/contacts/{contact}/favorite", favorite.Store).Name("contacts.favorite")
		route.Prefix("/contacts/{contact}").Name("contacts.").Resource("notes", routing.Resource{
			Store: notes.Store,
		})

		route.Resource("organizations", routing.Resource{
			Index:  organizations.Index,
			Show:   organizations.Show,
			Update: organizations.Update,
		})

		features := route.Prefix("/features").Name("features.")
		formRoutes(features.Prefix("/forms").Name("forms."))
		navigationRoutes(features.Prefix("/navigation").Name("navigation."))
		dataLoadingRoutes(features.Prefix("/data-loading").Name("data-loading."))
		prefetchingRoutes(features.Prefix("/prefetching").Name("prefetching."))
		stateRoutes(features.Prefix("/state").Name("state."))
		layoutRoutes(features.Prefix("/layouts").Name("layouts."))
		eventRoutes(features.Prefix("/events").Name("events."))
		errorRoutes(features.Prefix("/errors").Name("errors."))
		httpRoutes(features.Prefix("/http").Name("http."))
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func formRoutes(route *routing.Router) {
	route.Inertia("/use-form", "Features/Forms/UseForm").Name("use-form")
	route.Post("/use-form", useform.Store)

	route.Inertia("/form-component", "Features/Forms/FormComponent").Name("form-component")
	route.Post("/form-component", formcomponent.Store)

	route.Inertia("/file-uploads", "Features/Forms/FileUploads").Name("file-uploads")
	route.Post("/file-uploads", fileuploads.Store)

	route.Inertia("/validation", "Features/Forms/Validation").Name("validation")
	route.Post("/validation", formvalidation.Store)
	route.Post("/validation/secondary", secondaryvalidation.Store).Name("validation.secondary")

	route.Inertia("/precognition", "Features/Forms/Precognition").Name("precognition")
	route.Post("/precognition", precognition.Store)

	route.Get("/optimistic-updates", optimisticupdates.Show).Name("optimistic-updates")
	route.Post("/optimistic-toggle/{contact}", optimistictoggles.Store).Name("optimistic-toggle")

	route.Inertia("/use-form-context", "Features/Forms/UseFormContext").Name("use-form-context")

	route.Inertia("/dotted-keys", "Features/Forms/DottedKeys").Name("dotted-keys")
	route.Post("/dotted-keys", dottedkeys.Store)

	route.Get("/wayfinder", wayfinder.Show).Name("wayfinder")
}

func navigationRoutes(route *routing.Router) {
	route.Match([]string{http.MethodGet, "QUERY"}, "/links", links.Show).Name("links")
	route.Match([]string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}, "/links", links.Store)

	route.Get("/preserve-state", preservestate.Show).Name("preserve-state")
	route.Get("/preserve-scroll", preservescroll.Show).Name("preserve-scroll")
	route.Inertia("/view-transitions", "Features/Navigation/ViewTransitions").Name("view-transitions")

	route.Get("/history-management", historymanagement.Show).Name("history-management")
	route.Post("/history-management", historymanagement.Store)

	route.Get("/async-requests", asyncrequests.Show).Name("async-requests")
	route.Get("/async-slow", slowasyncrequests.Show).Name("async-slow")

	route.Get("/manual-visits", manualvisits.Show).Name("manual-visits")

	route.Get("/redirects", redirects.Show).Name("redirects")
	route.Post("/redirects/back", back.Store).Name("redirects.back")
	route.Post("/redirects/to-route", toroute.Store).Name("redirects.to-route")
	route.Post("/redirects/external", external.Store).Name("redirects.external")

	route.Get("/scroll-management", scrollmanagement.Show).Name("scroll-management")

	route.Get("/instant-visits", instantvisits.Show).Name("instant-visits")
	route.Get("/instant-visit-target", instantvisittarget.Show).Name("instant-visit-target")

	route.Match([]string{http.MethodGet, "QUERY"}, "/query-visits", queryvisits.Show).Name("query-visits")

	route.Get("/url-fragments", urlfragments.Show).Name("url-fragments")
	route.Match([]string{http.MethodGet, http.MethodPost}, "/url-fragments/redirect-hash", redirecthash.Show)
	route.Get("/url-fragments/preserve-target", preservetarget.Show)
	route.Get("/url-fragments/preserve-redirect", preserveredirect.Show)
}

func dataLoadingRoutes(route *routing.Router) {
	route.Get("/deferred-props", deferredprops.Show).Name("deferred-props")
	route.Get("/partial-reloads", partialreloads.Show).Name("partial-reloads")
	route.Get("/infinite-scroll", infinitescroll.Show).Name("infinite-scroll")
	route.Get("/when-visible", whenvisible.Show).Name("when-visible")
	route.Get("/polling", polling.Show).Name("polling")
	route.Get("/prop-merging", propmerging.Show).Name("prop-merging")
	route.Get("/once-props/{page?}", onceprops.Show).Where("page", routing.In("1", "2")).Name("once-props")
	route.Get("/optional-props", optionalprops.Show).Name("optional-props")

	route.Get("/big-integers", bigintegers.Show).Name("big-integers")
	route.Post("/big-integers", bigintegers.Store)

	route.Get("/live-props", liveprops.Show).Name("live-props")
	route.Middleware(middleware.ThrottleBroadcasts{}).Group(func(route *routing.Router) {
		route.Post("/live-props/votes", votes.Store).Name("live-props.votes")
		route.Post("/live-props/reactions", reactions.Store).Name("live-props.reactions")
		route.Post("/live-props/ticks", ticks.Store).Name("live-props.ticks")
	})
}

func prefetchingRoutes(route *routing.Router) {
	route.Inertia("/link-prefetch", "Features/Prefetching/LinkPrefetch").Name("link-prefetch")
	route.Inertia("/stale-while-revalidate", "Features/Prefetching/StaleWhileRevalidate").Name("stale-while-revalidate")
	route.Inertia("/manual-prefetch", "Features/Prefetching/ManualPrefetch").Name("manual-prefetch")
	route.Inertia("/cache-management", "Features/Prefetching/CacheManagement").Name("cache-management")
}

func stateRoutes(route *routing.Router) {
	route.Inertia("/remember", "Features/State/Remember").Name("remember")

	route.Inertia("/flash-data", "Features/State/FlashData").Name("flash-data")
	route.Post("/flash-data", flashdata.Store)
	route.Post("/flash-data/error", failures.Store).Name("flash-data.error")
	route.Post("/flash-data/warning", warnings.Store).Name("flash-data.warning")

	route.Inertia("/shared-props", "Features/State/SharedProps").Name("shared-props")
}

func layoutRoutes(route *routing.Router) {
	route.Inertia("/persistent-layouts", "Features/Layouts/PersistentLayouts").Name("persistent-layouts")
	route.Inertia("/persistent-layouts/page-2", "Features/Layouts/PersistentLayoutsPageTwo").Name("persistent-layouts.page-2")
	route.Inertia("/nested-layouts", "Features/Layouts/NestedLayouts").Name("nested-layouts")
	route.Inertia("/head", "Features/Layouts/Head").Name("head")
	route.Inertia("/layout-props", "Features/Layouts/LayoutProps").Name("layout-props")
}

func eventRoutes(route *routing.Router) {
	route.Inertia("/global-events", "Features/Events/GlobalEvents").Name("global-events")
	route.Post("/global-events/action", globalevents.Store).Name("global-events.action")

	route.Inertia("/once-events", "Features/Events/OnceEvents").Name("once-events")
	route.Post("/once-events/action", onceevents.Store).Name("once-events.action")

	route.Inertia("/visit-callbacks", "Features/Events/VisitCallbacks").Name("visit-callbacks")
	route.Post("/visit-callbacks/action", visitcallbacks.Store).Name("visit-callbacks.action")

	route.Inertia("/progress", "Features/Events/Progress").Name("progress")
	route.Get("/progress/slow", slowprogress.Show).Name("progress.slow")

	route.Inertia("/location-event", "Features/Events/LocationEvent").Name("location-event")
	route.Get("/location-event/deploy", deploys.Show).Name("location-event.deploy")
}

func errorRoutes(route *routing.Router) {
	route.Inertia("/http-exceptions", "Features/Errors/HttpExceptions").Name("http-exceptions")
	route.Get("/http-exceptions/{status}", httpexceptions.Show).
		Where("status", routing.In("403", "404", "500", "unhandled")).
		Name("http-exceptions.show")

	route.Inertia("/network-errors", "Features/Errors/NetworkErrors").Name("network-errors")
}

func httpRoutes(route *routing.Router) {
	route.Inertia("/use-http", "Features/Http/UseHttp").Name("use-http")
	route.Post("/use-http/api", usehttp.Store).Name("use-http.api")
}
