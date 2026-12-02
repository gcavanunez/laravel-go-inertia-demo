package useform

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/features/forms"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[forms.Profile]()
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "message", "Form submitted successfully! Name: "+form.Name)

	return web.Back()
}
