package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	"app/database/factories"
	"app/tests"
)

// signedIn returns a client logged in as a new user, as every demo page requires.
func signedIn(t *testing.T, with ...laraveltest.Option) *laraveltest.Client {
	client := tests.New(t, with...)
	user := client.Create(factories.User)

	return client.ActingAs(&user)
}

// inertia returns a client whose requests are Inertia visits, as the browser's are once the
// first page has loaded. It sends the current asset version, as the browser does, so a GET isn't
// answered with a 409 whenever a frontend build exists.
func inertia(client *laraveltest.Client) *laraveltest.Client {
	version, _ := vite.From(client.Context()).ManifestHash()

	return client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version)
}
