package polling

import (
	"context"
	"math/rand/v2"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/latency"
)

func Show(r *web.Request) *web.Response {
	contactCount, err := model.Query[models.Contact]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Features/DataLoading/Polling", inertia.Props{
		"currentTime": date.Now(r).Format(time.DateTime),
		// Lazy, so partial reloads that only ask for the current time skip the delay...
		"randomNumber": inertia.Lazy(func(ctx context.Context) (int, error) {
			if err := latency.Between(ctx, 500*time.Millisecond, 3*time.Second); err != nil {
				return 0, err
			}

			return rand.IntN(1000) + 1, nil
		}),
		"contactCount": contactCount,
	})
}
