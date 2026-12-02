package onceprops

import (
	"context"
	"math/rand/v2"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Generated struct {
	GeneratedAt string `json:"generatedAt"`
	Value       int    `json:"value"`
}

type Static struct {
	GeneratedAt string `json:"generatedAt"`
	RandomID    int    `json:"randomId"`
}

type Dynamic struct {
	Timestamp    string `json:"timestamp"`
	RandomNumber int    `json:"randomNumber"`
}

// Show resolves its once props only when the page doesn't have them yet, so moving between the
// demo's two pages keeps them, while the dynamic data changes on every visit.
func Show(r *web.Request) *web.Response {
	page := 1
	if r.PathValue("page") == "2" {
		page = 2
	}

	return inertia.Render("Features/DataLoading/OnceProps", inertia.Props{
		"page": page,
		"staticData": inertia.Lazy(func(ctx context.Context) (Static, error) {
			return Static{GeneratedAt: date.Now(ctx).Format(time.DateTime), RandomID: rand.IntN(9000) + 1000}, nil
		}).Once(),
		"freshData":    inertia.Lazy(generated).Once().Fresh(),
		"expiringData": inertia.Lazy(generated).Once().Until(date.Now(r).Add(5 * time.Second)),
		"aliasedData":  inertia.Lazy(generated).Once().As("shared-once-key"),
		"dynamicData": Dynamic{
			Timestamp:    date.Now(r).Format(time.DateTime),
			RandomNumber: rand.IntN(1000) + 1,
		},
	})
}

func generated(ctx context.Context) (Generated, error) {
	return Generated{GeneratedAt: date.Now(ctx).Format(time.DateTime), Value: rand.IntN(1000) + 1}, nil
}
