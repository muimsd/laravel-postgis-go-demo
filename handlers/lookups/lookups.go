package lookups

import (
	"net/url"

	"github.com/muimsd/laravel-postgis-go/postgis"
	"go.laravel.com/web"

	"app/actions"
)

type StoreLookup struct {
	Location postgis.Input[postgis.Point] `json:"location"`
}

// Store records where delivery was asked for, and shows who delivers there.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreLookup]()
	if err != nil {
		return web.Fail(err)
	}
	at, err := form.Location.Geometry()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordLookup(r, at); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/?" + url.Values{"at": {postgis.WKT(at)}}.Encode())
}
