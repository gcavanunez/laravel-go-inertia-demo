package usehttp

import (
	"cmp"

	"go.laravel.com/date"
	"go.laravel.com/web"
)

type Greeting struct {
	Name string `json:"name"`
}

type Reply struct {
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

// Store answers useHttp's request with plain JSON rather than an Inertia page.
func Store(r *web.Request) *web.Response {
	greeting, err := r.Bind[Greeting]()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(Reply{
		Message:   "Hello, " + cmp.Or(greeting.Name, "World") + "!",
		Timestamp: date.Now(r).UTC().Format("2006-01-02T15:04:05.000000Z"),
	})
}
