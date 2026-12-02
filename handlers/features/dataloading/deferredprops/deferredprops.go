package deferredprops

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/features/dataloading"
	"app/models"
	"app/support/latency"
)

// ErrReportUnavailable is the deferred report's failure, unless the page asks it to succeed.
var ErrReportUnavailable = errors.New("Upstream report service is unavailable.")

type SlowStats struct {
	TotalContacts  int `json:"totalContacts"`
	TotalFavorites int `json:"totalFavorites"`
}

type Report struct {
	Value int `json:"value"`
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("Features/DataLoading/DeferredProps", inertia.Props{
		"quickStat": "Loaded instantly",
		"slowStats": inertia.Defer(slowStats),
		// Fetched in a request of its own, in parallel with the default group...
		"heavyData": inertia.Defer(heavyData, "heavy"),
		// A failing prop is left out, while the rest of its group still loads...
		"flakyReport": inertia.Defer(func(ctx context.Context) (Report, error) {
			if err := latency.Simulate(ctx, 600*time.Millisecond); err != nil {
				return Report{}, err
			}

			if r.Header.Get("X-Force-Success") == "" {
				return Report{}, ErrReportUnavailable
			}

			return Report{Value: rand.IntN(9000) + 1000}, nil
		}).Rescue(),
	})
}

func slowStats(ctx context.Context) (SlowStats, error) {
	if err := latency.Simulate(ctx, 800*time.Millisecond); err != nil {
		return SlowStats{}, err
	}

	total, err := model.Query[models.Contact]().Count(ctx)
	if err != nil {
		return SlowStats{}, err
	}

	favorites, err := model.Query[models.Contact]().Scope(models.Favorites).Count(ctx)

	return SlowStats{TotalContacts: total, TotalFavorites: favorites}, err
}

func heavyData(ctx context.Context) ([]dataloading.ContactSummary, error) {
	if err := latency.Simulate(ctx, 1500*time.Millisecond); err != nil {
		return nil, err
	}

	contacts, err := model.Query[models.Contact]().Latest("created_at").OrderByDesc("id").Limit(5).Get(ctx)

	return dataloading.Summaries(contacts), err
}
