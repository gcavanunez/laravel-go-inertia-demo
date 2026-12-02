package wayfinder

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	contact, err := model.Query[models.Contact]().OrderBy("id").First(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Features/Forms/Wayfinder", inertia.Props{"sampleContact": contact})
}
