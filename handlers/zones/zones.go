// Package zones lets staff draw the areas that branches deliver to.
package zones

import (
	"context"
	"time"

	"github.com/muimsd/laravel-postgis-go/postgis"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// nearbyMetres is how far outside a zone a lookup may be to count as one that a
// slightly larger zone would serve.
const nearbyMetres = 500

type row struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	BranchName   string `json:"branch_name"`
	FeeCents     int    `json:"fee_cents"`
	MinimumCents int    `json:"minimum_cents"`
	// Size and Shared are in square metres. Shared is the part that other
	// branches deliver to as well.
	Size   float64 `json:"size"`
	Shared float64 `json:"shared"`
	Orders int     `json:"orders"`
	// JustOutside counts unserved lookups within nearbyMetres.
	JustOutside int `json:"just_outside"`
}

func Index(r *web.Request) *web.Response {
	since := time.Now().AddDate(0, 0, -30)

	// Merged first, because the zones of a branch may overlap each other.
	others := postgis.Func("ST_Union", postgis.Col("others.area").Geometry()).Geography()
	shared := db.Table("zones as others").
		WhereColumn("others.branch_id", "<>", "zones.branch_id").
		Scope(postgis.Intersects("others.area", postgis.Col("zones.area")).Where).
		Scope(postgis.Func("coalesce", postgis.Area(postgis.Func("ST_Intersection", others, postgis.Col("zones.area"))), 0).
			As("shared").Select)
	orders := db.Table("orders").
		SelectRaw("count(*)").
		WhereColumn("orders.zone_id", "=", "zones.id").
		WhereNe("orders.status", models.OrderCancelled).
		WhereGe("orders.created_at", since)

	// Many people ask from the same place, so each place is measured once. They
	// are grouped as geometries, because PostgreSQL can't hash a geography and
	// sorting them all is slow.
	place := postgis.Col("location").Geometry()
	places := db.Table("lookups").
		SelectRaw("count(*) as people").
		Scope(place.As("place").Select).
		Scope(place.Geography().As("location").Select).
		WhereGe("created_at", since).
		GroupBy("place")
	justOutside := db.TableSub(places, "lookups").
		JoinOn("zones", postgis.DWithin("zones.area", postgis.Col("lookups.location"), nearbyMetres).Where).
		Scope(actions.Unserved).
		Select("zones.id as zone_id").
		SelectRaw("sum(lookups.people)::bigint as people").
		GroupBy("zones.id")

	rows, err := db.Table("zones").
		Join("branches", "branches.id", "=", "zones.branch_id").
		Select("zones.id", "zones.name", "zones.fee_cents", "zones.minimum_cents", "branches.name as branch_name").
		Scope(postgis.Area("zones.area").As("size").Select).
		SelectSub(shared, "shared").
		SelectSub(orders, "orders").
		LeftJoinSub(justOutside, "just_outside", "just_outside.zone_id", "=", "zones.id").
		SelectRaw("coalesce(just_outside.people, 0) as just_outside").
		OrderBy("branches.name").
		OrderBy("zones.fee_cents").
		Get[row](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Zones/Index", inertia.Props{"rows": rows, "zones": inertia.Lazy(actions.ZoneMap)})
}

func Create(*web.Request) *web.Response {
	return inertia.Render("Zones/Edit", editor(nil))
}

func Edit(r *web.Request) *web.Response {
	zone, err := model.FromRoute[models.Zone](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Zones/Edit", editor(&zone))
}

func editor(zone *models.Zone) inertia.Props {
	return inertia.Props{
		"zone":     zone,
		"zones":    inertia.Lazy(actions.ZoneMap),
		"branches": inertia.Lazy(model.Query[models.Branch]().OrderBy("name").Get),
	}
}

type SaveZone struct {
	BranchID     int64                          `json:"branch_id"`
	Name         string                         `json:"name"`
	FeeCents     int                            `json:"fee_cents"`
	MinimumCents int                            `json:"minimum_cents"`
	Area         postgis.Input[postgis.Polygon] `json:"area"`
}

func (f *SaveZone) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BranchID, rule.Required, model.Exists[models.Branch]()),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.FeeCents, rule.Between(0, 5000)),
		rule.Field(&f.MinimumCents, rule.Between(0, 20000)),
		rule.Field(&f.Area, rule.Message(postgis.Valid, "The outline crosses itself. Move the corners so that its lines don't cross.")),
	)
}

// fill reads the form into the zone.
func fill(r *web.Request, zone *models.Zone) error {
	form, err := r.Validate[SaveZone]()
	if err != nil {
		return err
	}
	outline, err := form.Area.Geometry()
	if err != nil {
		return err
	}
	area := postgis.NewGeography(outline)
	if message, err := problem(r, area); err != nil {
		return err
	} else if message != "" {
		var invalid validation.Errors
		invalid.Add("area", message)

		return &web.InputError{Fields: invalid}
	}

	zone.BranchID = form.BranchID
	zone.Name = form.Name
	zone.FeeCents = form.FeeCents
	zone.MinimumCents = form.MinimumCents
	zone.Area = area

	return nil
}

// problem says why an area is the wrong size for a zone, or nothing when it isn't.
func problem(ctx context.Context, area postgis.Geography[postgis.Polygon]) (string, error) {
	size, err := db.SelectOne[float64](ctx, "select st_area(?::geography)", area)
	switch {
	case err != nil:
		return "", err
	case size < 10_000:
		return "The area is smaller than a hectare. Draw a larger one.", nil
	case size > 100_000_000:
		return "The area is larger than 100 km², which a cargo bike can't cover.", nil
	}

	return "", nil
}

func Store(r *web.Request) *web.Response {
	var zone models.Zone
	if err := fill(r, &zone); err != nil {
		return web.Fail(err)
	}
	if err := model.Create(r, &zone); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", zone.Name+" added")

	return web.RedirectRoute("zones.index")
}

func Update(r *web.Request) *web.Response {
	zone, err := model.FromRoute[models.Zone](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := fill(r, &zone); err != nil {
		return web.Fail(err)
	}
	if err := model.Save(r, &zone); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", zone.Name+" saved")

	return web.RedirectRoute("zones.index")
}

func Destroy(r *web.Request) *web.Response {
	zone, err := model.FromRoute[models.Zone](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &zone); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", zone.Name+" deleted")

	return web.RedirectRoute("zones.index")
}
