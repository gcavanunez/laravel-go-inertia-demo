package dashboard

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	recentActivity, err := model.Query[models.Note]().
		With("contact", "user").
		Latest("created_at").
		OrderByDesc("id").
		Limit(10).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Crm/Dashboard", inertia.Props{
		"totalContacts":      inertia.Defer(model.Query[models.Contact]().Count),
		"totalOrganizations": inertia.Defer(model.Query[models.Organization]().Count),
		"recentNotesCount":   inertia.Defer(recentNotesCount),
		"recentActivity":     recentActivity,
	})
}

func recentNotesCount(ctx context.Context) (int, error) {
	return model.Query[models.Note]().WhereGe("created_at", date.Now(ctx).AddDate(0, 0, -7)).Count(ctx)
}
