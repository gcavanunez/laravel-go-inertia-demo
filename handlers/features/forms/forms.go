// Package forms holds the input that several of the form demos share.
package forms

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// Profile is the form that the useForm, Form component, and useFormContext demos submit.
type Profile struct {
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	Bio       *string `json:"bio"`
	Role      string  `json:"role"`
	Subscribe bool    `json:"subscribe"`
}

func (f *Profile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Bio, rule.Max(1000)),
		rule.Field(&f.Role, rule.Required, rule.In("developer", "designer", "manager", "other")),
	)
}
