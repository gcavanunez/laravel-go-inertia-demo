package secondaryvalidation

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Post struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *Post) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required, rule.Min(10)),
	)
}

// Store validates into the secondaryForm error bag, so this form's errors stay apart from the
// page's other form.
func Store(r *web.Request) *web.Response {
	if _, err := r.ValidateIn[Post]("secondaryForm"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "message", "Secondary form submitted successfully!")

	return web.Back()
}
