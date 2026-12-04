package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Product = factory.New(func(fake *factory.Faker) models.Product {
	return models.Product{
		Name:        fake.Words(2),
		Description: new(fake.Sentence()),
		Price:       fake.Decimal(1, 500, 2),
	}
})
