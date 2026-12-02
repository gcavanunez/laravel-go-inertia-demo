package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Demo Demo
}

type Demo struct {
	// QueryMethod shows the demos that make QUERY requests. Not every host accepts the QUERY
	// method yet (Laravel Cloud rejects it), so DEMO_QUERY_METHOD=false hides them.
	QueryMethod bool
	// Latency slows the demos that show off loading states, as a real backend would be.
	// DEMO_LATENCY=false answers them right away, as the tests do.
	Latency bool
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Demo: Demo{
			QueryMethod: env.Bool("DEMO_QUERY_METHOD", true),
			Latency:     env.Bool("DEMO_LATENCY", true),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
