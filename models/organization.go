package models

import (
	"time"

	"go.laravel.com/model"
)

type Organization struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Contacts      []Contact `json:"contacts,omitzero" model:"has_many"`
	ContactsCount *int      `json:"contacts_count,omitzero" model:"count"`
}

// OrganizationsMatching narrows organizations to those whose name contains search.
func OrganizationsMatching(search string) func(*model.Builder[Organization]) *model.Builder[Organization] {
	return func(q *model.Builder[Organization]) *model.Builder[Organization] {
		return q.When(search != "", func(q *model.Builder[Organization]) *model.Builder[Organization] {
			return q.WhereLike("name", "%"+search+"%", false)
		})
	}
}
