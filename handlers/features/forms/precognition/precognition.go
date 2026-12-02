package precognition

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/support/precognitive"
)

type Account struct {
	Username             string `json:"username"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *Account) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Username, rule.Required, rule.Min(3), rule.Max(20), rule.AlphaDash),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
		rule.Field(&f.PasswordConfirmation, rule.Required, rule.Same(&f.Password)),
	)
}

func Store(r *web.Request) *web.Response {
	account, res := precognitive.Validate[Account](r)
	if res != nil {
		return res
	}

	inertia.Flash(r, "message", "Account created for "+account.Username+"!")

	return web.Back()
}
