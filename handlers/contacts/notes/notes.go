package notes

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NoteForm struct {
	Body string `json:"body"`
}

func (f *NoteForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required))
}

func Store(r *web.Request) *web.Response {
	contact, err := model.FromRoute[models.Contact](r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NoteForm]()
	if err != nil {
		return web.Fail(err)
	}

	note := models.Note{Body: form.Body, ContactID: contact.ID, UserID: models.CurrentUser(r).ID}
	if err := model.Create(r, &note); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "message", "Note added.")

	return web.Back()
}
