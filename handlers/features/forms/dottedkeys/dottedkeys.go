package dottedkeys

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// Profile arrives with dotted keys, such as user.name, which Inertia's form helpers nest.
type Profile struct {
	User    User     `json:"user"`
	Address Address  `json:"address"`
	Tags    []string `json:"tags"`
}

func (f *Profile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Tags, rule.Each(rule.Max(50))),
	)
}

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (u *User) Rules() validation.Rules {
	return validation.For(u,
		rule.Field(&u.Name, rule.Required, rule.Max(255)).Label("name"),
		rule.Field(&u.Email, rule.Required, rule.Email, rule.Max(255)).Label("email"),
	)
}

type Address struct {
	Street string `json:"street"`
	City   string `json:"city"`
}

func (a *Address) Rules() validation.Rules {
	return validation.For(a,
		rule.Field(&a.Street, rule.Required, rule.Max(255)).Label("street"),
		rule.Field(&a.City, rule.Required, rule.Max(255)).Label("city"),
	)
}

func Store(r *web.Request) *web.Response {
	profile, err := r.Validate[Profile]()
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "message", "Form submitted successfully!")
	inertia.Flash(r, "parsedData", profile)

	return web.Back()
}
