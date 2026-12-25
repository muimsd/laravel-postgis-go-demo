package seeders

import (
	"context"
	"crypto/rand"
	"math"
	mathrand "math/rand/v2"
	"time"

	"github.com/muimsd/laravel-postgis-go/postgis"
	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

// The shape of a zone, as its reach in metres in each direction from the
// branch, counterclockwise from the east.
type outline []float64

var branches = []struct {
	name, address string
	x, y          float64
	near, far     outline
}{
	{
		"Kreuzberg", "Oranienstraße, Kreuzberg", 13.4188, 52.5015,
		outline{1150, 900, 1050, 1300, 1000, 1200, 1350, 900, 750, 1000},
		outline{2300, 1700, 1500, 1900, 2500, 2600, 2300, 1500, 1200, 1900},
	},
	{
		"Prenzlauer Berg", "Kastanienallee, Prenzlauer Berg", 13.4100, 52.5390,
		outline{1200, 1300, 1100, 900, 800, 750, 900, 1000, 1150, 1250},
		outline{2600, 2400, 1900, 1500, 1200, 1300, 1700, 1600, 2100, 2500},
	},
	{
		"Neukölln", "Weserstraße, Neukölln", 13.4380, 52.4865,
		outline{1000, 850, 800, 950, 1200, 1250, 1300, 1400, 1100, 950},
		outline{1900, 1600, 1300, 1500, 1900, 2400, 2700, 2900, 2300, 2000},
	},
	{
		"Charlottenburg", "Kantstraße, Charlottenburg", 13.3150, 52.5065,
		outline{1400, 1200, 900, 850, 1000, 1200, 1100, 1000, 1200, 1500},
		outline{2700, 2100, 1600, 1500, 2100, 2500, 2100, 1900, 2200, 2800},
	},
}

var products = []models.Product{
	{Name: "Rye sourdough, 1 kg", PriceCents: 690},
	{Name: "Seeded spelt loaf", PriceCents: 620},
	{Name: "Baguette", PriceCents: 280},
	{Name: "Laugenbrezel", PriceCents: 160},
	{Name: "Schrippen, bag of 6", PriceCents: 330},
	{Name: "Franzbrötchen", PriceCents: 290},
	{Name: "Butter croissant", PriceCents: 260},
	{Name: "Plum streusel, slice", PriceCents: 380},
}

// Where people ask for delivery. The last three have no branch.
var hotspots = []struct {
	x, y, spread float64
	lookups      int
}{
	{13.4188, 52.5015, 1400, 90},
	{13.4100, 52.5390, 1500, 80},
	{13.4380, 52.4865, 1300, 70},
	{13.3150, 52.5065, 1500, 60},
	{13.3560, 52.5500, 800, 110}, // Wedding
	{13.4990, 52.5140, 900, 60},  // Lichtenberg
	{13.3530, 52.4830, 600, 45},  // Schöneberg
}

func database(ctx context.Context) error {
	if _, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Mika Sommer"
		user.Email = "staff@example.com"
	}); err != nil {
		return err
	}
	if err := model.CreateMany(ctx, products); err != nil {
		return err
	}

	for _, b := range branches {
		branch := models.Branch{Name: b.name, Address: b.address, Location: at(b.x, b.y)}
		if err := model.Create(ctx, &branch); err != nil {
			return err
		}
		zones := []models.Zone{
			{BranchID: branch.ID, Name: b.name + " near", FeeCents: 0, MinimumCents: 1000, Area: area(b.x, b.y, b.near)},
			{BranchID: branch.ID, Name: b.name + " far", FeeCents: 290, MinimumCents: 1800, Area: area(b.x, b.y, b.far)},
		}
		if err := model.CreateMany(ctx, zones); err != nil {
			return err
		}
	}

	// The same demand each time.
	random := mathrand.New(mathrand.NewPCG(1, 2))
	var lookups []models.Lookup
	for _, h := range hotspots {
		for range h.lookups {
			x, y := move(h.x, h.y, math.Abs(random.NormFloat64())*h.spread, random.Float64()*2*math.Pi)
			lookups = append(lookups, models.Lookup{
				Location:  at(x, y),
				CreatedAt: time.Now().Add(-time.Duration(random.IntN(28*24)) * time.Hour),
			})
		}
	}
	if err := model.InsertMany(ctx, lookups); err != nil {
		return err
	}

	return orders(ctx, random, lookups)
}

// orders places one for some of the lookups that a branch delivers to.
func orders(ctx context.Context, random *mathrand.Rand, lookups []models.Lookup) error {
	streets := []string{"Lindenstraße", "Gartenweg", "Marktstraße", "Am Kanal", "Schulstraße"}
	statuses := []models.OrderStatus{models.OrderDelivered, models.OrderDelivered, models.OrderDelivered, models.OrderCancelled}
	names := []string{"Jona Weber", "Alex Yilmaz", "Kim Schulz", "Robin Nowak", "Sascha Klein", "Noa Fischer"}

	placed := 0
	for i := 0; i < len(lookups); i += 6 {
		offers, err := actions.Offers(ctx, lookups[i].Location)
		if err != nil {
			return err
		}
		if len(offers) == 0 {
			continue
		}
		offer, first, second := offers[0], products[random.IntN(4)], products[4+random.IntN(4)]
		items := []models.OrderItem{
			{Name: first.Name, PriceCents: first.PriceCents, Quantity: 2},
			{Name: second.Name, PriceCents: second.PriceCents, Quantity: 3 + random.IntN(3)},
		}
		subtotal := items[0].PriceCents*items[0].Quantity + items[1].PriceCents*items[1].Quantity
		status := statuses[random.IntN(len(statuses))]
		if placed%9 == 0 {
			status = models.OrderPlaced
		}
		order := models.Order{
			Token: rand.Text(), BranchID: offer.BranchID, ZoneID: &offer.ZoneID, Status: status,
			Name: names[random.IntN(len(names))], Phone: "+49 30 5550 " + string(rune('1'+random.IntN(9))) + "00",
			Address:       streets[random.IntN(len(streets))] + " " + string(rune('1'+random.IntN(9))),
			SubtotalCents: subtotal, FeeCents: offer.FeeCents, Location: lookups[i].Location,
			CreatedAt: lookups[i].CreatedAt,
		}
		if err := model.Create(ctx, &order); err != nil {
			return err
		}
		if err := model.CreateManyRelated(ctx, &order, items); err != nil {
			return err
		}
		placed++
	}

	return nil
}

func at(x, y float64) postgis.Geography[postgis.Point] {
	return postgis.NewGeography(postgis.NewPoint(x, y))
}

func area(x, y float64, reach outline) postgis.Geography[postgis.Polygon] {
	corners := make([][2]float64, len(reach))
	for i, metres := range reach {
		corners[i][0], corners[i][1] = move(x, y, metres, 2*math.Pi*float64(i)/float64(len(reach)))
	}

	return postgis.NewGeography(postgis.NewPolygon(postgis.Ring(postgis.XYCoords(corners)...)))
}

// move returns the position some metres away, for the short distances here.
func move(x, y, metres, angle float64) (float64, float64) {
	const degree = 111_320 // metres of latitude

	return x + metres*math.Cos(angle)/(degree*math.Cos(y*math.Pi/180)), y + metres*math.Sin(angle)/degree
}
