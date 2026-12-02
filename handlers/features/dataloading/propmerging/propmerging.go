package propmerging

import (
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Notification struct {
	ID      int    `json:"id"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

type Activity struct {
	ID      int    `json:"id"`
	Action  string `json:"action"`
	Subject string `json:"subject"`
	Time    string `json:"time"`
}

type Contact struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Updated string `json:"updated"`
}

var (
	types    = []string{"info", "success", "warning", "error", "alert", "update", "reminder", "system", "promo", "social"}
	actions  = []string{"created", "updated", "deleted", "restored", "archived", "published"}
	subjects = []string{"Contact", "Organization", "Note", "Invoice", "Report", "Task"}
	pool     = []string{"Alice", "Bob", "Charlie", "Diana", "Eve"}
)

// Show sends one new notification and activity on each visit, which the page appends and
// prepends to the ones it has. Each partial reload also sends one more contact from the pool,
// which the page matches on ID, until a reset starts over.
func Show(r *web.Request) *web.Response {
	now := date.Now(r).Format(time.TimeOnly)

	contacts := make([]Contact, contactCount(r))
	for i := range contacts {
		contacts[i] = Contact{ID: i + 1, Name: pool[i], Updated: now}
	}

	return inertia.Render("Features/DataLoading/PropMerging", inertia.Props{
		"notifications": inertia.Merge([]Notification{{
			ID:      rand.IntN(9000) + 1000,
			Message: "Notification at " + now,
			Type:    pick(types),
		}}),
		"activities": inertia.Merge([]Activity{{
			ID:      rand.IntN(9000) + 1000,
			Action:  pick(actions),
			Subject: pick(subjects),
			Time:    now,
		}}).Prepend(),
		"contacts":  inertia.Merge(contacts).MatchOn("id"),
		"timestamp": date.Now(r).Format(time.DateTime),
	})
}

func contactCount(r *web.Request) int {
	count := 1

	reset := slices.Contains(strings.Split(r.Header.Get("X-Inertia-Reset"), ","), "contacts")
	if !reset && r.Header.Get("X-Inertia-Partial-Data") != "" {
		previous, ok := r.Session().Value[int]("prop_merging_count")
		if !ok {
			previous = 1
		}

		count = min(previous+1, len(pool))
	}

	r.Session().Put("prop_merging_count", count)

	return count
}

func pick(items []string) string {
	return items[rand.IntN(len(items))]
}
