package seeders

import (
	"context"
	"math/rand/v2"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// Demo creates the CRM's organizations, contacts, and notes, all written by the demo user.
func Demo(ctx context.Context) error {
	user, err := model.Query[models.User]().WhereEq("email", Email).First(ctx)
	if err != nil {
		return err
	}

	organizations, err := factories.Organization.CreateMany(ctx, 15)
	if err != nil {
		return err
	}

	contacts, err := factories.Contact.Recycle(organizations).CreateMany(ctx, 75)
	if err != nil {
		return err
	}

	unaffiliated, err := factories.ContactWithoutOrganization.CreateMany(ctx, 25)
	if err != nil {
		return err
	}

	return notes(ctx, user, append(contacts, unaffiliated...))
}

// notes gives 40 random contacts one to five notes each.
func notes(ctx context.Context, user models.User, contacts []models.Contact) error {
	for _, i := range rand.Perm(len(contacts))[:40] {
		_, err := factories.Note.For("user", user).For("contact", contacts[i]).CreateMany(ctx, rand.IntN(5)+1)
		if err != nil {
			return err
		}
	}

	return nil
}
