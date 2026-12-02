package scrollmanagement

import (
	"fmt"
	"math/rand/v2"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Item struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

var descriptions = []string{
	"Scroll down, then visit another page and come back.",
	"Inertia restores the scroll position of every scroll region.",
	"Mark a container with scroll-region to track it.",
	"Preserve scroll keeps your place across partial reloads.",
	"Reset scroll sends the page back to the top.",
	"Long lists are where scroll management earns its keep.",
}

func Show(r *web.Request) *web.Response {
	items := make([]Item, 50)
	for i := range items {
		items[i] = Item{
			ID:          i + 1,
			Title:       fmt.Sprintf("Item #%d", i+1),
			Description: descriptions[rand.IntN(len(descriptions))],
		}
	}

	return inertia.Render("Features/Navigation/ScrollManagement", inertia.Props{
		"timestamp": date.Now(r).Format(time.DateTime),
		"items":     items,
	})
}
