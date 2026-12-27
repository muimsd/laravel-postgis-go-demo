package factories

import (
	"github.com/muimsd/laravel-postgis-go/postgis"
	"go.laravel.com/factory"

	"app/models"
)

// Branch is at Alexanderplatz.
var Branch = factory.New(func(fake *factory.Faker) models.Branch {
	return models.Branch{
		Name:     "Kruste " + fake.LastName(),
		Address:  fake.StreetAddress(),
		Location: postgis.NewGeography(postgis.NewPoint(13.4132, 52.5219)),
	}
})

// Zone reaches about a kilometre from Alexanderplatz.
var Zone = factory.New(func(*factory.Faker) models.Zone {
	return models.Zone{
		Name:         "Around the corner",
		FeeCents:     200,
		MinimumCents: 1000,
		Area:         Square(13.4132, 52.5219, 0.01),
	}
}).For(Branch)

var Product = factory.New(func(*factory.Faker) models.Product {
	return models.Product{Name: "Rye loaf", PriceCents: 550}
})

// Order is for Alexanderplatz.
var Order = factory.New(func(fake *factory.Faker) models.Order {
	return models.Order{
		Token:    fake.UUID(),
		Status:   models.OrderPlaced,
		Name:     fake.Name(),
		Phone:    "+49 30 5550100",
		Address:  fake.StreetAddress(),
		Location: postgis.NewGeography(postgis.NewPoint(13.4132, 52.5219)),
	}
}).For(Branch)

// Square returns an area that reaches the given degrees from its center.
func Square(x, y, reach float64) postgis.Geography[postgis.Polygon] {
	return postgis.NewGeography(postgis.NewPolygon(postgis.Ring(postgis.XYCoords([][2]float64{
		{x - reach, y - reach}, {x + reach, y - reach}, {x + reach, y + reach}, {x - reach, y + reach},
	})...)))
}
