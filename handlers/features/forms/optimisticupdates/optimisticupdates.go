package optimisticupdates

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	contacts, err := model.Query[models.Contact]().Latest("created_at").OrderByDesc("id").Limit(10).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Features/Forms/OptimisticUpdates", inertia.Props{"contacts": contacts})
}
