package favorite

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Store toggles whether the contact is a favorite.
func Store(r *web.Request) *web.Response {
	contact, err := model.FromRoute[models.Contact](r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &contact, db.Values{"is_favorite": !contact.IsFavorite}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "message", Message(contact))

	return web.Back()
}

// Message confirms a change to whether the contact is a favorite.
func Message(contact models.Contact) string {
	if contact.IsFavorite {
		return "Added to favorites."
	}

	return "Removed from favorites."
}
