// Package dataloading holds what the data loading demos share.
package dataloading

import "app/models"

// ContactSummary is a contact as the data loading demos list it.
type ContactSummary struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Summaries(contacts []models.Contact) []ContactSummary {
	summaries := make([]ContactSummary, len(contacts))
	for i, contact := range contacts {
		summaries[i] = ContactSummary{ID: contact.ID, Name: contact.Name()}
	}

	return summaries
}
