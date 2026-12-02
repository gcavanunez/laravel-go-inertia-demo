package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Note = factory.New(func(fake *factory.Faker) models.Note {
	return models.Note{Body: fake.Paragraph()}
}).For("contact", Contact).For("user", User)
