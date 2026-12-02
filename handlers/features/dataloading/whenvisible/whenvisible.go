package whenvisible

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/features/dataloading"
	"app/models"
	"app/support/latency"
)

type Totals struct {
	TotalContacts int    `json:"totalContacts"`
	Generated     string `json:"generated"`
}

// Show sends each section only when the page asks for it, once the section scrolls into view.
func Show(r *web.Request) *web.Response {
	return inertia.Render("Features/DataLoading/WhenVisible", inertia.Props{
		"section1": inertia.Optional(firstContacts),
		"section2": inertia.Optional(totals),
		"section3": inertia.Optional(favorites),
	})
}

func firstContacts(ctx context.Context) ([]dataloading.ContactSummary, error) {
	if err := latency.Simulate(ctx, 500*time.Millisecond); err != nil {
		return nil, err
	}

	contacts, err := model.Query[models.Contact]().OrderBy("id").Limit(3).Get(ctx)

	return dataloading.Summaries(contacts), err
}

func totals(ctx context.Context) (Totals, error) {
	if err := latency.Simulate(ctx, 800*time.Millisecond); err != nil {
		return Totals{}, err
	}

	total, err := model.Query[models.Contact]().Count(ctx)

	return Totals{TotalContacts: total, Generated: date.Now(ctx).Format(time.DateTime)}, err
}

func favorites(ctx context.Context) ([]dataloading.ContactSummary, error) {
	if err := latency.Simulate(ctx, 600*time.Millisecond); err != nil {
		return nil, err
	}

	contacts, err := model.Query[models.Contact]().Scope(models.Favorites).OrderBy("id").Limit(5).Get(ctx)

	return dataloading.Summaries(contacts), err
}
