package models

import (
	"time"

	"go.laravel.com/model"
)

type Contact struct {
	ID             int64     `json:"id"`
	FirstName      string    `json:"first_name"`
	LastName       string    `json:"last_name"`
	Email          *string   `json:"email"`
	Phone          *string   `json:"phone"`
	OrganizationID *int64    `json:"organization_id"`
	IsFavorite     bool      `json:"is_favorite"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Organization *Organization `json:"organization,omitzero" model:"belongs_to"`
	Notes        []Note        `json:"notes,omitzero" model:"has_many"`
}

func (c Contact) Name() string {
	return c.FirstName + " " + c.LastName
}

// ContactsMatching narrows contacts to those whose first name, last name, or email contains search.
func ContactsMatching(search string) func(*model.Builder[Contact]) *model.Builder[Contact] {
	return func(q *model.Builder[Contact]) *model.Builder[Contact] {
		return q.When(search != "", func(q *model.Builder[Contact]) *model.Builder[Contact] {
			pattern := "%" + search + "%"

			return q.WhereGroup(func(q *model.Builder[Contact]) *model.Builder[Contact] {
				return q.WhereLike("first_name", pattern, false).
					OrWhereLike("last_name", pattern, false).
					OrWhereLike("email", pattern, false)
			})
		})
	}
}

func Favorites(q *model.Builder[Contact]) *model.Builder[Contact] {
	return q.WhereEq("is_favorite", true)
}
