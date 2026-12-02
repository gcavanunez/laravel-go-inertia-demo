package feature_test

import (
	"net/http"
	"testing"
)

func TestHandledErrorsRenderTheErrorPage(t *testing.T) {
	client := signedIn(t)

	for status, code := range map[string]int{"403": 403, "404": 404, "500": 500} {
		inertia(client).Get("/features/errors/http-exceptions/"+status).
			AssertStatus(code).
			AssertInertia("ErrorPage").
			AssertProp("error.status", code)
	}
}

func TestUnhandledErrorsArePlainResponses(t *testing.T) {
	client := signedIn(t)

	inertia(client).Get("/features/errors/http-exceptions/unhandled").
		AssertStatus(http.StatusTeapot).
		AssertHeaderMissing("X-Inertia").
		AssertSee("418 | I'm a teapot")
}

func TestUnknownPagesRenderTheErrorPage(t *testing.T) {
	client := signedIn(t)

	client.Get("/nowhere").AssertNotFound().AssertInertia("ErrorPage").AssertProp("error.status", 404)
	client.Get("/features/errors/http-exceptions/402").AssertNotFound()
}

func TestTheRootViewAppliesTheSavedAppearance(t *testing.T) {
	client := signedIn(t)

	client.WithCookie("appearance", "dark").Get("/dashboard").AssertSeeHTML(`<html lang="en" class="dark">`)
	client.Get("/dashboard").AssertSeeHTML(`<html lang="en">`)
}
