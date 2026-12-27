package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/muimsd/laravel-postgis-go/postgis"
	"go.laravel.com/db"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	alexanderplatz = "POINT(13.4132 52.5219)"
	potsdam        = "POINT(13.0645 52.3906)"
)

func point(x, y float64) map[string]any {
	return map[string]any{"type": "Point", "coordinates": []float64{x, y}}
}

func shop(at string) string { return "/?at=" + url.QueryEscape(at) }

func TestTheShopShowsWhoDeliversToAPlace(t *testing.T) {
	client := tests.New(t)
	zone := client.Create(factories.Zone)

	client.Get(shop(alexanderplatz)).AssertOK().AssertInertia("Home").
		AssertPropCount("offers", 1).
		AssertProp("offers.0.zone_id", zone.ID).
		AssertProp("offers.0.fee_cents", 200).
		AssertProp("offers.0.distance", 0).
		AssertPropCount("nearest", 0).
		AssertProp("at.type", "Point").
		AssertProp("zones.type", "FeatureCollection").
		AssertPropCount("zones.features", 1)
}

func TestAPlaceThatNoZoneCoversGetsTheNearestBranches(t *testing.T) {
	client := tests.New(t)
	zone := client.Create(factories.Zone)
	client.Create(factories.Branch, func(b *models.Branch) {
		b.Location = postgis.NewGeography(postgis.NewPoint(13.06, 52.39))
		b.Name = "Potsdam"
	})

	response := client.Get(shop(potsdam)).AssertOK().
		AssertPropCount("offers", 0).
		AssertPropCount("nearest", 2).
		AssertProp("nearest.0.name", "Potsdam").
		AssertProp("nearest.1.id", zone.BranchID)
	if metres := response.Prop[float64]("nearest.0.distance"); metres < 250 || metres > 400 {
		t.Errorf("the distance is %v m", metres)
	}
}

func TestABranchOffersTheCheapestOfItsZones(t *testing.T) {
	client := tests.New(t)
	near := client.Create(factories.Zone, func(z *models.Zone) { z.FeeCents = 0 })
	client.Create(factories.Zone, func(z *models.Zone) { z.BranchID = near.BranchID; z.FeeCents = 300 })
	other := client.Create(factories.Zone, func(z *models.Zone) { z.FeeCents = 100 })

	client.Get(shop(alexanderplatz)).
		AssertPropCount("offers", 2).
		AssertProp("offers.0.zone_id", near.ID).
		AssertProp("offers.1.zone_id", other.ID)
}

func TestTheBranchWithFewerOpenOrdersComesFirst(t *testing.T) {
	client := tests.New(t)
	order := func(zone models.Zone, status models.OrderStatus) {
		client.Create(factories.Order, func(o *models.Order) { o.BranchID = zone.BranchID; o.Status = status })
	}
	busy, quiet := client.Create(factories.Zone), client.Create(factories.Zone)
	order(busy, models.OrderPlaced)
	order(busy, models.OrderOnTheWay)
	order(quiet, models.OrderPlaced)
	for range 3 {
		order(quiet, models.OrderDelivered)
		order(quiet, models.OrderCancelled)
	}

	client.Get(shop(alexanderplatz)).
		AssertPropCount("offers", 2).
		AssertProp("offers.0.zone_id", quiet.ID).
		AssertProp("offers.0.open_orders", 1).
		AssertProp("offers.1.zone_id", busy.ID).
		AssertProp("offers.1.open_orders", 2)
}

func TestACheaperBranchComesFirstEvenWhenItIsBusy(t *testing.T) {
	client := tests.New(t)
	cheap := client.Create(factories.Zone, func(z *models.Zone) { z.FeeCents = 100 })
	client.Create(factories.Zone)
	client.Create(factories.Order, func(o *models.Order) { o.BranchID = cheap.BranchID })

	client.Get(shop(alexanderplatz)).
		AssertProp("offers.0.zone_id", cheap.ID).
		AssertProp("offers.0.open_orders", 1).
		AssertProp("offers.1.open_orders", 0)
}

func TestTheShopWithoutAPlace(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/", "/?at=here", shop("POINT(52.52 113.4)")} {
		client.Get(path).AssertOK().AssertProp("at", nil).AssertPropCount("offers", 0)
	}
}

func TestAskingForDeliveryRecordsTheRoughPlace(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().PostJSON("/lookups", map[string]any{"location": point(13.41321234, 52.52194321)}).
		AssertRedirect("/?at=POINT+%2813.41321234+52.52194321%29")

	client.AssertDatabaseCount("lookups", 1)
	client.AssertDatabaseHas("lookups", db.Values{"location": postgis.NewGeography(postgis.NewPoint(13.413, 52.522))})
	client.PostJSON("/lookups", map[string]any{"location": point(13.4, 100)}).AssertInvalid("location.type")
}

func TestPlacingAnOrder(t *testing.T) {
	client := tests.New(t)
	zone := client.Create(factories.Zone)
	bread := client.Create(factories.Product)
	order := func(change func(map[string]any)) map[string]any {
		body := map[string]any{
			"zone_id": zone.ID, "location": point(13.4132, 52.5219),
			"name": "Kim Schulz", "phone": "+49 30 5550100", "address": "Alexanderplatz 1",
			"items": []map[string]any{{"product_id": bread.ID, "quantity": 2}},
		}
		change(body)

		return body
	}

	client.PostJSON("/orders", order(func(map[string]any) {})).AssertOK().AssertInertia("Orders/Show").
		AssertProp("order.subtotal_cents", 1100).
		AssertProp("order.fee_cents", 200).
		AssertProp("order.status", "placed").
		AssertProp("order.items.0.name", "Rye loaf")

	client.PostJSON("/orders", order(func(o map[string]any) { o["location"] = point(13.0645, 52.3906) })).
		AssertInvalid("zone_id")
	client.PostJSON("/orders", order(func(o map[string]any) {
		o["items"] = []map[string]any{{"product_id": bread.ID, "quantity": 1}}
	})).AssertInvalidMessage("items", "delivers from €10.00")
	client.PostJSON("/orders", order(func(o map[string]any) {
		o["items"] = []map[string]any{{"product_id": bread.ID + 1000, "quantity": 9}}
	})).AssertInvalid("items")
	client.PostJSON("/orders", order(func(o map[string]any) { delete(o, "location") })).AssertInvalid("location.type")
	client.AssertDatabaseCount("orders", 1)

	client.Get("/orders/not-a-token").AssertStatus(http.StatusNotFound)
}

func TestTheDistanceToAnOverlappingZoneIsFromItsOwnBranch(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Zone)
	at := postgis.NewGeography(postgis.NewPoint(13.4132, 52.5264)) // 500 m north

	offers, err := actions.Offers(client.Context(), at)
	if err != nil || len(offers) != 1 || offers[0].Distance < 495 || offers[0].Distance > 505 {
		t.Errorf("got %+v, %v", offers, err)
	}
}
