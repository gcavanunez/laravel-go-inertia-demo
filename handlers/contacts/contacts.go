package contacts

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
	Search   string `json:"search"`
	Favorite bool   `json:"favorite"`
}

type ContactForm struct {
	FirstName      string  `json:"first_name"`
	LastName       string  `json:"last_name"`
	Email          *string `json:"email"`
	Phone          *string `json:"phone"`
	OrganizationID *int64  `json:"organization_id"`
}

func (f *ContactForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FirstName, rule.Required, rule.Max(255)),
		rule.Field(&f.LastName, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(255)),
		rule.Field(&f.OrganizationID, model.Exists[models.Organization]()),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Contacts/Index", inertia.Props{
		"contacts": inertia.Scroll(func(ctx context.Context) (any, error) {
			return model.Query[models.Contact]().
				With("organization").
				Scope(models.ContactsMatching(filters.Search)).
				When(filters.Favorite, models.Favorites).
				OrderBy("first_name").
				OrderBy("last_name").
				OrderBy("id").
				CursorPaginate(ctx, r.Page(15))
		}),
		"filters": filters,
	})
}

func Create(r *web.Request) *web.Response {
	organizations, err := model.Query[models.Organization]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Contacts/Create", inertia.Props{"organizations": organizations})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ContactForm]()
	if err != nil {
		return web.Fail(err)
	}

	contact := models.Contact{
		FirstName:      form.FirstName,
		LastName:       form.LastName,
		Email:          form.Email,
		Phone:          form.Phone,
		OrganizationID: form.OrganizationID,
	}
	if err := model.Create(r, &contact); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "message", "Contact created.")

	return web.RedirectRoute("contacts.show", "contact", &contact)
}

func Show(r *web.Request) *web.Response {
	contact, err := model.Query[models.Contact]().With("organization").FromRoute(r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	notes := model.Query[models.Note]().
		WhereEq("contact_id", contact.ID).
		With("user").
		Latest("created_at").
		OrderByDesc("id")

	return inertia.Render("Contacts/Show", inertia.Props{
		"contact": contact,
		"notes":   inertia.Defer(notes.Get),
	})
}

func Edit(r *web.Request) *web.Response {
	contact, err := model.Query[models.Contact]().With("organization").FromRoute(r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	organizations, err := model.Query[models.Organization]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Contacts/Edit", inertia.Props{
		"contact":       contact,
		"organizations": organizations,
	})
}

func Update(r *web.Request) *web.Response {
	contact, err := model.FromRoute[models.Contact](r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ContactForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &contact, db.Values{
		"first_name":      form.FirstName,
		"last_name":       form.LastName,
		"email":           form.Email,
		"phone":           form.Phone,
		"organization_id": form.OrganizationID,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "message", "Contact updated.")

	return web.RedirectRoute("contacts.show", "contact", &contact)
}

func Destroy(r *web.Request) *web.Response {
	contact, err := model.FromRoute[models.Contact](r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &contact); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "message", "Contact deleted.")

	return web.RedirectRoute("contacts.index")
}
