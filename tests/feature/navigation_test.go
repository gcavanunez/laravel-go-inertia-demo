package feature_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

func TestLinksAcceptEveryMethod(t *testing.T) {
	client := signedIn(t)

	client.Get("/features/navigation/links").
		AssertInertia("Features/Navigation/Links").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Has("timestamp") })

	from := client.From("/features/navigation/links")
	for method, res := range map[string]*webtest.Response{
		"POST":   from.Post("/features/navigation/links", nil),
		"PUT":    from.Put("/features/navigation/links", nil),
		"PATCH":  from.Patch("/features/navigation/links", nil),
		"DELETE": from.Delete("/features/navigation/links"),
	} {
		if message := res.Flash[string]("message"); !strings.HasPrefix(message, method+" request received at ") {
			t.Errorf("a %s link flashed %q", method, message)
		}
	}

	query(client, "/features/navigation/links", "{}").AssertInertia("Features/Navigation/Links")
}

func TestQueryVisitsFilterWithTheRequestBody(t *testing.T) {
	client := signedIn(t)
	ada := client.Create(factories.Contact, func(c *models.Contact) { c.FirstName = "Ada"; c.IsFavorite = true })
	client.Create(factories.Contact, func(c *models.Contact) { c.FirstName = "Grace"; c.IsFavorite = false })

	client.Get("/features/navigation/query-visits").
		AssertInertia("Features/Navigation/QueryVisits").
		AssertProp("lastRequest.method", "GET").
		AssertProp("lastRequest.body", nil).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("contacts", 2).Count("organizations", 2)
		})

	body := `{"search":"","organizations":[],"favorites":true}`
	query(client, "/features/navigation/query-visits", body).
		AssertOK().
		AssertProp("filters.favorites", true).
		AssertProp("lastRequest.method", "QUERY").
		AssertProp("lastRequest.body", body).
		AssertProp("contacts.0.id", ada.ID).
		AssertProp("contacts.0.isFavorite", true).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("contacts", 1)
		})
}

func TestQueryVisitsCountTheirMatchesLater(t *testing.T) {
	client := signedIn(t)
	client.CreateMany(3, factories.Contact)

	client.Get("/features/navigation/query-visits").
		AssertDeferred("matches").
		LoadDeferredProps().
		AssertProp("matches", 3)
}

func TestQueryDemosCanBeHidden(t *testing.T) {
	client := signedIn(t, laraveltest.Env(map[string]string{"DEMO_QUERY_METHOD": "false"}))

	client.Get("/features/navigation/query-visits").AssertNotFound()
	client.Get("/dashboard").AssertProp("queryMethod", false)
}

func TestRedirectsFlashWhereTheyLand(t *testing.T) {
	client := signedIn(t)

	client.From("/features/navigation/redirects").Post("/features/navigation/redirects/back", nil).
		AssertRedirect("/features/navigation/redirects").
		AssertFlash("message", "Redirected back via web.Back()")

	client.From("/dashboard").Post("/features/navigation/redirects/to-route", nil).
		AssertRedirect("/features/navigation/redirects").
		AssertInertia("Features/Navigation/Redirects").
		AssertFlash("message", "Redirected via web.RedirectRoute()")
}

func TestExternalAndFragmentRedirectsBecomeConflicts(t *testing.T) {
	client := inertia(signedIn(t))

	client.Post("/features/navigation/redirects/external", nil).
		AssertConflict().
		AssertHeader("X-Inertia-Location", "https://cloud.laravel.com")

	client.WithoutRedirects().Get("/features/navigation/url-fragments/redirect-hash").
		AssertConflict().
		AssertHeader("X-Inertia-Redirect", "/features/navigation/url-fragments#server-section")
}

func TestPreservedFragmentsReachTheTargetPage(t *testing.T) {
	client := signedIn(t)

	client.WithoutRedirects().Get("/features/navigation/url-fragments/preserve-redirect").
		AssertRedirect("/features/navigation/url-fragments/preserve-target")

	client.Get("/features/navigation/url-fragments/preserve-target").
		AssertInertia("Features/Navigation/UrlFragments").
		AssertProp("redirectedFrom", "preserveFragment redirect")
}

func TestHistoryManagementReadsTheVisitNumber(t *testing.T) {
	client := signedIn(t)

	client.Get("/features/navigation/history-management?visit=3").
		AssertInertia("Features/Navigation/HistoryManagement").
		AssertProp("visit", 3)

	client.Post("/features/navigation/history-management", nil).
		AssertRedirect("/features/navigation/history-management").
		AssertProp("visit", 0)
}

func TestSlowPagesRenderTheirComponents(t *testing.T) {
	client := signedIn(t)

	inertia(client).Get("/features/navigation/async-requests").AssertInertia("Features/Navigation/AsyncRequests")
	client.Get("/features/navigation/async-slow?delay=9").AssertInertia("Features/Navigation/AsyncRequests")
	client.Get("/features/navigation/instant-visit-target").
		AssertInertia("Features/Navigation/InstantVisitTarget").
		AssertProp("greeting", "Hello from the server!").
		AssertProp("items.2.name", "Server Item C")
}

func TestScrollManagementListsFiftyItems(t *testing.T) {
	client := signedIn(t)

	client.Get("/features/navigation/scroll-management").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("items", 50).Equals("items.49.title", "Item #50")
	})
}

// query sends an Inertia QUERY visit, which carries its filters in a JSON body.
func query(client *laraveltest.Client, path, body string) *webtest.Response {
	request := httptest.NewRequest("QUERY", path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "text/html, application/xhtml+xml")
	request.Header.Set("X-Inertia", "true")

	return client.Do(request)
}
