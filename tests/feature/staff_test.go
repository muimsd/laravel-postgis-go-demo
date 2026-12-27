package feature_test

import (
	"math"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/muimsd/laravel-postgis-go/postgis"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func staff(t *testing.T) *laraveltest.Client {
	t.Helper()
	client := tests.New(t)
	user := client.Create(factories.User)

	return client.ActingAs(&user)
}

func area(corners ...[2]float64) map[string]any {
	return map[string]any{"type": "Polygon", "coordinates": [][][2]float64{append(corners, corners[0])}}
}

func TestGuestsMustLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for _, path := range []string{"/dashboard", "/zones", "/zones/create", "/deliveries", "/dashboard/demand/0/0/0"} {
		client.Get(path).AssertRedirect("/login")
	}
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).AssertInvalid("email")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
}

func TestDrawingAZone(t *testing.T) {
	client := staff(t)
	branch := client.Create(factories.Branch)
	zone := func(area map[string]any) map[string]any {
		return map[string]any{"branch_id": branch.ID, "name": "Mitte", "fee_cents": 150, "minimum_cents": 1200, "area": area}
	}

	client.PostJSON("/zones", zone(area([2]float64{13.40, 52.51}, [2]float64{13.43, 52.51}, [2]float64{13.43, 52.53}, [2]float64{13.40, 52.53}))).
		AssertRedirect("/zones").AssertInertia("Zones/Index").
		AssertPropCount("rows", 1).
		AssertProp("rows.0.name", "Mitte")
	offers, err := actions.Offers(client.Context(), postgis.NewGeography(postgis.NewPoint(13.4132, 52.5219)))
	if err != nil || len(offers) != 1 || offers[0].FeeCents != 150 {
		t.Errorf("got %+v, %v", offers, err)
	}

	bowtie := area([2]float64{13.40, 52.51}, [2]float64{13.43, 52.53}, [2]float64{13.43, 52.51}, [2]float64{13.40, 52.53})
	client.PostJSON("/zones", zone(bowtie)).AssertInvalidMessage("area", "crosses itself")
	tiny := area([2]float64{13.40, 52.51}, [2]float64{13.4001, 52.51}, [2]float64{13.4001, 52.5101})
	client.PostJSON("/zones", zone(tiny)).AssertInvalidMessage("area", "smaller than a hectare")
	huge := area([2]float64{13, 52}, [2]float64{14, 52}, [2]float64{14, 53})
	client.PostJSON("/zones", zone(huge)).AssertInvalidMessage("area", "larger than 100 km²")
	client.PostJSON("/zones", zone(point(13.4, 52.5))).AssertInvalid("area.type")
	client.AssertDatabaseCount("zones", 1)
}

func TestChangingAndDeletingAZone(t *testing.T) {
	client := staff(t)
	zone := client.Create(factories.Zone)

	client.PutJSON(zonePath(&zone), map[string]any{
		"branch_id": zone.BranchID, "name": "Smaller", "fee_cents": 0, "minimum_cents": 0,
		"area": area([2]float64{13.41, 52.52}, [2]float64{13.42, 52.52}, [2]float64{13.42, 52.53}),
	}).AssertRedirect("/zones")
	client.Refresh(&zone)
	if ring := zone.Area.V.Rings[0]; zone.Name != "Smaller" || len(ring) != 4 {
		t.Errorf("got %s with %v", zone.Name, ring)
	}

	client.DeleteJSON(zonePath(&zone)).AssertRedirect("/zones")
	client.AssertModelMissing(&zone)
}

func TestTheZoneListMeasuresZones(t *testing.T) {
	client := staff(t)
	first := client.Create(factories.Zone, func(z *models.Zone) { z.Area = factories.Square(13.40, 52.52, 0.01) })
	// Its western half is the eastern half of the first.
	second := client.Create(factories.Zone, func(z *models.Zone) { z.Area = factories.Square(13.41, 52.52, 0.01) })
	// The second branch has a zone inside that one, which must not count twice.
	inside := client.Create(factories.Zone, func(z *models.Zone) {
		z.BranchID = second.BranchID
		z.Area = factories.Square(13.405, 52.52, 0.004)
	})
	// The same branch's own zone isn't shared with anyone but the second's.
	client.Create(factories.Zone, func(z *models.Zone) { z.BranchID = first.BranchID; z.Area = factories.Square(13.30, 52.52, 0.01) })
	for _, x := range []float64{
		13.40,  // served
		13.424, // 270 m outside the second zone
		13.424, // someone else, from the same place
		13.45,  // 2 km outside
	} {
		if err := model.Create(client.Context(), &models.Lookup{Location: postgis.NewGeography(postgis.NewPoint(x, 52.52))}); err != nil {
			t.Fatal(err)
		}
	}

	rows := client.Get("/zones").AssertOK().AssertPropCount("rows", 4).Prop[[]struct {
		ID          int64   `json:"id"`
		Size        float64 `json:"size"`
		Shared      float64 `json:"shared"`
		JustOutside int     `json:"just_outside"`
	}]("rows")
	for _, row := range rows {
		if row.ID != inside.ID && math.Abs(row.Size-3_020_000) > 10_000 {
			t.Errorf("the size is %v", row.Size)
		}
		if row.ID == first.ID && (row.Shared < 1_450_000 || row.Shared > 1_550_000) {
			t.Errorf("the shared part is %v", row.Shared)
		}
		want := 0
		if row.ID == second.ID {
			want = 2
		}
		if row.JustOutside != want {
			t.Errorf("%d lookups are just outside zone %d, not %d", row.JustOutside, row.ID, want)
		}
	}

	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard").
		AssertProp("summary.lookups", 4).
		AssertProp("summary.unserved", 3)
}

func TestTheDashboardWithoutZones(t *testing.T) {
	staff(t).Get("/dashboard").AssertOK().AssertProp("summary.covered_area", 0)
}

func TestTheDemandMapLosesPlacesThatAZoneCovers(t *testing.T) {
	client := staff(t)
	if err := actions.RecordLookup(client.Context(), postgis.NewPoint(13.4132, 52.5219)); err != nil {
		t.Fatal(err)
	}

	tile := client.Get("/dashboard/demand/10/550/335").AssertOK().AssertHeader("Content-Type", postgis.TileContentType)
	if !strings.Contains(tile.Body, "demand") {
		t.Errorf("the tile is %q", tile.Body)
	}
	client.Create(factories.Zone)
	client.Get("/dashboard/demand/10/550/335").AssertStatus(http.StatusNoContent)
	client.Get("/dashboard/demand/1/9/9").AssertBadRequest()
}

func TestDeliveringAnOrder(t *testing.T) {
	client := staff(t)
	branch := client.Create(factories.Branch)
	order := models.Order{
		Token: "secret", BranchID: branch.ID, Status: models.OrderPlaced, Name: "Kim", Phone: "1", Address: "A 1",
		Location: branch.Location,
	}
	if err := model.Create(client.Context(), &order); err != nil {
		t.Fatal(err)
	}

	client.Get("/deliveries").AssertOK().AssertInertia("Deliveries/Index").AssertPropCount("orders.data", 1)
	client.PatchJSON(deliveryPath(&order), map[string]any{"status": "on_the_way"}).AssertValid()
	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "on_the_way"})
	client.PatchJSON(deliveryPath(&order), map[string]any{"status": "eaten"}).AssertInvalid("status")
}

func TestTheSeederFillsEveryPage(t *testing.T) {
	client := staff(t).Seed()

	client.Get(shop("POINT(13.4188 52.5015)")).AssertOK().AssertProp("offers.0.branch_name", "Kreuzberg")
	client.Get("/zones").AssertOK().AssertPropCount("rows", 8)
	client.Get("/dashboard").AssertOK()
	client.Get("/deliveries").AssertOK()
}
