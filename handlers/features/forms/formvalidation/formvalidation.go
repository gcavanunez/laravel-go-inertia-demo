package formvalidation

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Signup struct {
	Name    string  `json:"name"`
	Email   string  `json:"email"`
	Age     int     `json:"age"`
	Website *string `json:"website"`
}

func (f *Signup) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message("Please enter your full name."),
			rule.Max(255),
		),
		rule.Field(&f.Email,
			rule.Required.Message("We need your email address."),
			rule.Email.Message("That doesn't look like a valid email."),
			rule.Max(255),
		),
		rule.Field(&f.Age,
			rule.Required.Message("Please enter your age."),
			rule.Min(18).Message("You must be at least 18 years old."),
			rule.Max(120).Message("Please enter a valid age."),
		),
		rule.Field(&f.Website,
			rule.URL.Message("Please enter a valid URL (e.g., https://example.com)."),
			rule.Max(255),
		),
	)
}

func Store(r *web.Request) *web.Response {
	if _, err := r.Validate[Signup](); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "message", "Primary form submitted successfully!")

	return web.Back()
}
