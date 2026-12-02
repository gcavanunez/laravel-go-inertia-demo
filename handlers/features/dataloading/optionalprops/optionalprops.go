package optionalprops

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

type Regular struct {
	Timestamp string `json:"timestamp"`
	Message   string `json:"message"`
}

type Optional struct {
	GeneratedAt string                       `json:"generatedAt"`
	Contacts    []dataloading.ContactSummary `json:"contacts"`
}

type Deferred struct {
	GeneratedAt   string `json:"generatedAt"`
	TotalContacts int    `json:"totalContacts"`
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("Features/DataLoading/OptionalProps", inertia.Props{
		"regularData": Regular{
			Timestamp: date.Now(r).Format(time.DateTime),
			Message:   "This prop is always included in the response.",
		},
		"optionalData": inertia.Optional(optional),
		"deferredData": inertia.Defer(deferred),
	})
}

func optional(ctx context.Context) (Optional, error) {
	if err := latency.Simulate(ctx, 500*time.Millisecond); err != nil {
		return Optional{}, err
	}

	contacts, err := model.Query[models.Contact]().OrderBy("id").Limit(3).Get(ctx)

	return Optional{GeneratedAt: date.Now(ctx).Format(time.DateTime), Contacts: dataloading.Summaries(contacts)}, err
}

func deferred(ctx context.Context) (Deferred, error) {
	if err := latency.Simulate(ctx, 600*time.Millisecond); err != nil {
		return Deferred{}, err
	}

	total, err := model.Query[models.Contact]().Count(ctx)

	return Deferred{GeneratedAt: date.Now(ctx).Format(time.DateTime), TotalContacts: total}, err
}
