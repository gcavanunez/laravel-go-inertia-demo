package infinitescroll

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Favorites bool `json:"favorites"`
}

func Show(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Features/DataLoading/InfiniteScroll", inertia.Props{
		"contacts": inertia.Scroll(func(ctx context.Context) (any, error) {
			return model.Query[models.Contact]().
				When(filters.Favorites, models.Favorites).
				Latest("created_at").
				OrderByDesc("id").
				CursorPaginate(ctx, r.Page(10))
		}),
	})
}
