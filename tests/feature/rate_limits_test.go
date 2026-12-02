package feature_test

import (
	"testing"
)

func TestPagesAreLimitedPerVisitor(t *testing.T) {
	client := signedIn(t)

	for range 120 {
		client.Get("/features/state/remember").AssertOK()
	}

	client.Get("/features/state/remember").AssertTooManyRequests().AssertInertia("ErrorPage")

	client.WithIP("203.0.113.7").Get("/features/state/remember").AssertOK()
}

func TestPartialReloadsHaveTheirOwnHigherLimit(t *testing.T) {
	client := signedIn(t)

	for range 120 {
		client.Get("/features/state/remember").AssertOK()
	}

	inertia(client).
		WithHeader("X-Inertia-Partial-Component", "Features/DataLoading/Polling").
		WithHeader("X-Inertia-Partial-Data", "currentTime").
		Get("/features/data-loading/polling").
		AssertOK()
}

func TestLiveBroadcastsAreLimitedPerVisitor(t *testing.T) {
	client := signedIn(t)

	for range 30 {
		client.PostJSON("/features/data-loading/live-props/reactions", map[string]any{"reaction": "heart"}).AssertNoContent()
	}

	client.PostJSON("/features/data-loading/live-props/reactions", map[string]any{"reaction": "heart"}).
		AssertTooManyRequests()
}
