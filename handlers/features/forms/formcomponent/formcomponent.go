package formcomponent

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/features/forms"
	"app/support/precognitive"
)

func Store(r *web.Request) *web.Response {
	form, res := precognitive.Validate[forms.Profile](r)
	if res != nil {
		return res
	}

	inertia.Flash(r, "message", "Form submitted successfully! Name: "+form.Name)

	return web.Back()
}
