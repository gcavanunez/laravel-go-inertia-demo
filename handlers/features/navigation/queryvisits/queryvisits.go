package queryvisits

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type Filters struct {
	Search        string  `json:"search"`
	Organizations []int64 `json:"organizations"`
	Favorites     bool    `json:"favorites"`
}

type Organization struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Contact struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	Organization *string `json:"organization"`
	IsFavorite   bool    `json:"isFavorite"`
}

type Request struct {
	Method string  `json:"method"`
	Body   *string `json:"body"`
	At     string  `json:"at"`
}

// Show filters contacts. A GET visit sends the filters in its query string, and a QUERY visit
// sends them in its body, like a POST that's as safe to repeat as a GET.
func Show(r *web.Request) *web.Response {
	if !services.From(r).Demo.QueryMethod {
		return web.Abort(http.StatusNotFound)
	}

	filters, err := filtersOf(r)
	if err != nil {
		return web.Fail(err)
	}

	organizations, err := model.Query[models.Organization]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	body, err := r.PeekBody(64 << 10)
	if err != nil {
		return web.Fail(err)
	}

	contacts := matching(filters)

	return inertia.Render("Features/Navigation/QueryVisits", inertia.Props{
		"filters":       filters,
		"organizations": summaries(organizations),
		"contacts": inertia.Lazy(func(ctx context.Context) ([]Contact, error) {
			found, err := contacts.With("organization").OrderBy("last_name").Limit(8).Get(ctx)

			return rows(found), err
		}),
		"matches": inertia.Defer(contacts.Count),
		"lastRequest": inertia.Lazy(func(ctx context.Context) (Request, error) {
			request := Request{Method: r.Method, At: date.Now(ctx).Format("15:04:05.000")}
			if len(body) > 0 {
				request.Body = new(string(body))
			}

			return request, nil
		}),
	})
}

func filtersOf(r *web.Request) (Filters, error) {
	if r.Method == "QUERY" {
		return r.Bind[Filters]()
	}

	return r.Query[Filters]()
}

func matching(filters Filters) *model.Builder[models.Contact] {
	return model.Query[models.Contact]().
		Scope(models.ContactsMatching(filters.Search)).
		When(len(filters.Organizations) > 0, func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
			return q.WhereIn("organization_id", filters.Organizations)
		}).
		When(filters.Favorites, models.Favorites)
}

func summaries(organizations []models.Organization) []Organization {
	summaries := make([]Organization, len(organizations))
	for i, organization := range organizations {
		summaries[i] = Organization{ID: organization.ID, Name: organization.Name}
	}

	return summaries
}

func rows(contacts []models.Contact) []Contact {
	rows := make([]Contact, len(contacts))
	for i, contact := range contacts {
		rows[i] = Contact{ID: contact.ID, Name: contact.Name(), IsFavorite: contact.IsFavorite}
		if contact.Organization != nil {
			rows[i].Organization = &contact.Organization.Name
		}
	}

	return rows
}
