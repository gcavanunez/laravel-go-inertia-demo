package seeders

import (
	"context"

	"app/database/factories"
	"app/models"
)

// Email is the address of the demo login that every visitor shares.
const Email = "test@example.com"

func users(ctx context.Context) error {
	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = Email
	})

	return err
}
