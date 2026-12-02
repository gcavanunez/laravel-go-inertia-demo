package feature_test

import (
	"testing"

	"app/handlers/features/events/deploys"
)

func TestEventActionsFlashAMessage(t *testing.T) {
	client := signedIn(t)

	for path, message := range map[string]string{
		"/features/events/global-events":   "Action completed successfully!",
		"/features/events/once-events":     "One-shot action fired!",
		"/features/events/visit-callbacks": "Visit callback action completed!",
	} {
		client.From(path).Post(path+"/action", nil).AssertRedirect(path).AssertFlash("message", message)
	}
}

func TestTheSlowProgressPageRendersTheProgressDemo(t *testing.T) {
	client := signedIn(t)

	client.Get("/features/events/progress/slow").AssertInertia("Features/Events/Progress")
}

func TestAFakeDeployReportsANewAssetVersion(t *testing.T) {
	client := signedIn(t)

	inertia(client).Get("/features/events/location-event/deploy").
		AssertConflict().
		AssertHeaderContains("X-Inertia-Location", "/features/events/location-event/deploy").
		AssertHeader("X-Inertia-Version", deploys.NewVersion)

	client.From("/features/events/location-event").WithoutRedirects().
		Get("/features/events/location-event/deploy").
		AssertRedirect("/features/events/location-event")
}
