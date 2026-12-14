package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		PublicID:     fake.UUID(),
		Name:         fake.Name(),
		Role:         "user",
		Email:        fake.Unique().Email(),
		PasswordHash: fake.Password(),
	}
})
