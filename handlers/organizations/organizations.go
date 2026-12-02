package organizations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Search string `json:"search"`
}

type OrganizationForm struct {
	Name string `json:"name"`
}

func (f *OrganizationForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)))
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	organizations, err := model.Query[models.Organization]().
		WithCount("contacts").
		Scope(models.OrganizationsMatching(filters.Search)).
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Organizations/Index", inertia.Props{
		"organizations": organizations.WithQueryString(),
		"filters":       filters,
	})
}

func Show(r *web.Request) *web.Response {
	organization, err := model.Query[models.Organization]().WithCount("contacts").FromRoute(r, "organization")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Organizations/Show", inertia.Props{
		"organization": organization,
		"contacts": inertia.Scroll(func(ctx context.Context) (any, error) {
			return model.Query[models.Contact]().
				WhereEq("organization_id", organization.ID).
				OrderBy("first_name").
				OrderBy("last_name").
				OrderBy("id").
				CursorPaginate(ctx, r.Page(15))
		}),
	})
}

func Update(r *web.Request) *web.Response {
	organization, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[OrganizationForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &organization, db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "message", "Organization updated.")

	return web.Back()
}
