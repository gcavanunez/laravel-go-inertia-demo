package optimistictoggles

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/contacts/favorite"
	"app/models"
	"app/support/latency"
)

type Toggle struct {
	SimulateError bool `json:"simulate_error"`
}

// Store toggles a contact's favorite after a pause, so the page shows its optimistic update in
// the meantime, or fails on request so the page rolls the update back.
func Store(r *web.Request) *web.Response {
	contact, err := model.FromRoute[models.Contact](r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	toggle, err := r.Bind[Toggle]()
	if err != nil {
		return web.Fail(err)
	}

	if err := latency.Simulate(r, time.Second); err != nil {
		return web.Fail(err)
	}

	if toggle.SimulateError {
		return web.Invalid("contact", "Simulated validation error for optimistic update rollback demo.")
	}

	if err := model.Update(r, &contact, db.Values{"is_favorite": !contact.IsFavorite}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "message", favorite.Message(contact))

	return web.Back()
}
