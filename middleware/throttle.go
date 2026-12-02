package middleware

import (
	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

// Everyone shares the demo login, so these throttles count visitors by IP address rather than by
// user.

// ThrottleRequests limits every page. Partial reloads get their own, higher limit, so the
// polling demos don't hit it.
type ThrottleRequests struct{}

func (ThrottleRequests) Handle(r *web.Request, next web.Next) *web.Response {
	if r.Header.Get("X-Inertia-Partial-Component") != "" {
		return middleware.ThrottlePerMinute(600).WithBucket("partial").WithKey(r.IP()).Handle(r, next)
	}

	return middleware.ThrottlePerMinute(120).WithBucket("global").WithKey(r.IP()).Handle(r, next)
}

// ThrottleBroadcasts keeps each visitor from flooding the live props demo's channel, which
// broadcasts to every other visitor.
type ThrottleBroadcasts struct{}

func (ThrottleBroadcasts) Handle(r *web.Request, next web.Next) *web.Response {
	return middleware.ThrottlePerMinute(30).WithBucket("broadcasts").WithKey(r.IP()).Handle(r, next)
}
