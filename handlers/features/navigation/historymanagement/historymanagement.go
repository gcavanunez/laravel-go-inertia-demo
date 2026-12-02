package historymanagement

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Visit struct {
	Visit int `json:"visit"`
}

func Show(r *web.Request) *web.Response {
	visit, err := r.Query[Visit]()
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Features/Navigation/HistoryManagement", inertia.Props{
		"visit":     visit.Visit,
		"timestamp": date.Now(r).Format(time.DateTime),
	})
}

func Store(r *web.Request) *web.Response {
	return web.RedirectRoute("features.navigation.history-management")
}
