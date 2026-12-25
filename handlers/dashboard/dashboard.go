package dashboard

import (
	"time"

	"github.com/muimsd/laravel-postgis-go/postgis"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type summary struct {
	Lookups  int `json:"lookups"`
	Unserved int `json:"unserved"`
	// CoveredArea is in square metres, and counts overlaps once.
	CoveredArea float64 `json:"covered_area"`
}

// Show is the demand map: where people ask for delivery, and who covers it.
func Show(r *web.Request) *web.Response {
	since := time.Now().AddDate(0, 0, -30)
	var totals summary
	var err error
	if totals.Lookups, err = db.Table("lookups").WhereGe("created_at", since).Count(r); err != nil {
		return web.Fail(err)
	}
	if totals.Unserved, err = db.Table("lookups").WhereGe("created_at", since).Scope(actions.Unserved).Count(r); err != nil {
		return web.Fail(err)
	}
	covered, err := db.Table("zones").
		Scope(postgis.Area(postgis.Func("ST_Union", postgis.Col("area").Geometry()).Geography()).As("area").Select).
		First[struct{ Area *float64 }](r)
	if err != nil {
		return web.Fail(err)
	}
	if covered.Area != nil {
		totals.CoveredArea = *covered.Area
	}

	return inertia.Render("Dashboard", inertia.Props{
		"summary":  totals,
		"zones":    inertia.Lazy(actions.ZoneMap),
		"branches": inertia.Lazy(model.Query[models.Branch]().OrderBy("name").Get),
	})
}
