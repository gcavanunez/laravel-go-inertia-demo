package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheHomePageSendsVisitorsToLogIn(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/").AssertRedirect("/login")
}

func TestTheLoginScreenRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestEmailAddressesAreMatchedWhateverTheirCase(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {"  " + strings.ToUpper(user.Email) + " "}, "password": {"password"}}).
		AssertAuthenticatedAs(&user)
}

func TestRememberedUsersGetARememberMeCookie(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}, "remember": {"on"}}).
		AssertCookiePresent("remember_web")
}

func TestUsersCannotLogInWithTheWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestLoginAttemptsAreThrottled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	wrong := url.Values{"email": {user.Email}, "password": {"wrong"}}

	for range 5 {
		client.From("/login").Post("/login", wrong).AssertInvalidMessage("email", "do not match")
	}

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "Too many login attempts").
		AssertGuest()
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()

	client.WithoutRedirects().Get("/dashboard").AssertRedirect("/login")
}

func TestGuestsAreSentToLogIn(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/features/forms/use-form").AssertRedirect("/login")
}

func TestGuestsReturnToThePageTheyAskedForOnceLoggedIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.WithoutRedirects().Get("/contacts").AssertRedirect("/login")

	client.WithoutRedirects().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/contacts")
}

func TestSignedInUsersSkipTheLoginScreen(t *testing.T) {
	client := signedIn(t)

	client.WithoutRedirects().Get("/login").AssertRedirect("/dashboard")
}

func TestPagesShareTheSignedInUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").
		AssertProp("auth.user.email", user.Email).
		AssertPropMissing("auth.user.password").
		AssertProp("sidebarOpen", true).
		AssertProp("queryMethod", true)

	client.Get("/login").AssertProp("auth.user", nil)
}

func TestTheSidebarRemembersBeingClosed(t *testing.T) {
	client := signedIn(t)

	client.WithCookie("sidebar_state", "false").Get("/dashboard").AssertProp("sidebarOpen", false)
}
