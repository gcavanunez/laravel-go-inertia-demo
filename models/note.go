package models

import "time"

type Note struct {
	ID        int64     `json:"id"`
	Body      string    `json:"body"`
	ContactID int64     `json:"contact_id"`
	UserID    int64     `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Contact *Contact `json:"contact,omitzero" model:"belongs_to"`
	User    *User    `json:"user,omitzero" model:"belongs_to"`
}
