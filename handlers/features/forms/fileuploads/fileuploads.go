package fileuploads

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Uploads struct {
	Photo *web.Upload   `json:"photo"`
	Files []*web.Upload `json:"files"`
}

func (f *Uploads) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Photo, rule.Image, rule.Max(2048)),
		rule.Field(&f.Files, rule.Max(5), rule.Each(rule.File, rule.Max(5120))),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Uploads]()
	if err != nil {
		return web.Fail(err)
	}

	count := len(form.Files)
	if form.Photo != nil {
		count++
	}

	inertia.Flash(r, "message", fmt.Sprintf("Uploaded %d file(s) successfully!", count))

	return web.Back()
}
