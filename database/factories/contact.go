package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// ContactWithoutOrganization makes a contact that belongs to no organization.
var ContactWithoutOrganization = factory.New(func(fake *factory.Faker) models.Contact {
	return models.Contact{
		FirstName:  fake.FirstName(),
		LastName:   fake.LastName(),
		Email:      new(fake.Unique().Email()),
		Phone:      new(fake.PhoneNumber()),
		IsFavorite: fake.Boolean(20),
	}
})

// Contact makes a contact at an organization of its own, unless the caller recycles organizations.
var Contact = ContactWithoutOrganization.For("organization", Organization)

func Favorite(_ *factory.Faker, contact *models.Contact) {
	contact.IsFavorite = true
}
