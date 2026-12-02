package partialreloads

import (
	"context"
	"math/rand/v2"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

type Stats struct {
	Total     int `json:"total"`
	Favorites int `json:"favorites"`
}

// Show resolves each prop only when the response includes it, so a partial reload runs only the
// work for the props it asks for.
func Show(r *web.Request) *web.Response {
	return inertia.Render("Features/DataLoading/PartialReloads", inertia.Props{
		"users": inertia.Lazy(func(context.Context) ([]User, error) {
			return []User{
				{ID: 1, Name: "Alice", Role: "Admin"},
				{ID: 2, Name: "Bob", Role: "Editor"},
				{ID: 3, Name: "Charlie", Role: "Viewer"},
			}, nil
		}),
		"stats": inertia.Lazy(stats),
		"timestamp": inertia.Lazy(func(ctx context.Context) (string, error) {
			return date.Now(ctx).Format(time.DateTime), nil
		}),
		"randomNumber": inertia.Lazy(func(context.Context) (int, error) {
			return rand.IntN(1000) + 1, nil
		}),
	})
}

func stats(ctx context.Context) (Stats, error) {
	total, err := model.Query[models.Contact]().Count(ctx)
	if err != nil {
		return Stats{}, err
	}

	favorites, err := model.Query[models.Contact]().Scope(models.Favorites).Count(ctx)

	return Stats{Total: total, Favorites: favorites}, err
}
