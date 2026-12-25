package home

import (
	"github.com/muimsd/laravel-postgis-go/postgis"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Show is the shop. With ?at=POINT(13.4 52.5), it lists who delivers there.
func Show(r *web.Request) *web.Response {
	var filters struct {
		At *postgis.Geography[postgis.Point] `json:"at"`
	}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"branches": inertia.Lazy(model.Query[models.Branch]().OrderBy("name").Get),
		"products": inertia.Lazy(model.Query[models.Product]().OrderBy("id").Get),
		"zones":    inertia.Lazy(actions.ZoneMap),
		"at":       filters.At,
		"offers":   []actions.Offer{},
		"nearest":  []actions.NearbyBranch{},
	}
	if filters.At == nil {
		return inertia.Render("Home", props)
	}

	offers, err := actions.Offers(r, *filters.At)
	if err != nil {
		return web.Fail(err)
	}
	props["offers"] = offers
	if len(offers) == 0 {
		nearest, err := actions.NearestBranches(r, *filters.At, 2)
		if err != nil {
			return web.Fail(err)
		}
		props["nearest"] = nearest
	}

	return inertia.Render("Home", props)
}
