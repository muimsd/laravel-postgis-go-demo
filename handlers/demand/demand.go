// Package demand serves map tiles of the places that no zone covers.
package demand

import (
	"net/http"
	"time"

	"github.com/muimsd/laravel-postgis-go/postgis"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
)

var layer = postgis.TileLayer{Name: "demand", Geometry: "location"}

func Show(r *web.Request) *web.Response {
	var tile [3]int
	for i, name := range []string{"z", "x", "y"} {
		n, err := r.PathInt(name)
		if err != nil {
			return web.Fail(err)
		}
		tile[i] = int(n)
	}

	unserved := db.Table("lookups").
		WhereGe("created_at", time.Now().AddDate(0, 0, -30)).
		Scope(actions.Unserved).
		OrderByDesc("id")
	body, err := layer.Render(r, unserved, tile[0], tile[1], tile[2])
	if err != nil {
		return web.Fail(err)
	}
	if len(body) == 0 {
		return web.NoContent()
	}

	return &web.Response{Header: http.Header{"Content-Type": {postgis.TileContentType}}, Body: body}
}
