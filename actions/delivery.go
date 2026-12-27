// Package actions holds the bakery's delivery rules.
package actions

import (
	"context"
	"math"

	"github.com/muimsd/laravel-postgis-go/postgis"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type At = postgis.Geography[postgis.Point]

// Offer is what a branch charges to deliver to an address.
type Offer struct {
	ZoneID        int64  `json:"zone_id"`
	BranchID      int64  `json:"branch_id"`
	BranchName    string `json:"branch_name"`
	BranchAddress string `json:"branch_address"`
	FeeCents      int    `json:"fee_cents"`
	MinimumCents  int    `json:"minimum_cents"`
	// OpenOrders is how many orders the branch is busy with.
	OpenOrders int `json:"open_orders"`
	// Distance is in metres from the branch.
	Distance float64 `json:"distance"`
}

// Offers returns the branches that deliver to a place: cheapest first, then
// least busy, then nearest. A branch whose zones overlap there offers the
// cheapest of them.
func Offers(ctx context.Context, at At) ([]Offer, error) {
	open := db.Table("orders").
		SelectRaw("count(*)").
		WhereColumn("orders.branch_id", "=", "branches.id").
		WhereIn("orders.status", []models.OrderStatus{models.OrderPlaced, models.OrderOnTheWay})

	found, err := db.Table("zones").
		Join("branches", "branches.id", "=", "zones.branch_id").
		Scope(postgis.Covers("zones.area", at).Where).
		Select(
			"zones.id as zone_id", "zones.fee_cents", "zones.minimum_cents",
			"branches.id as branch_id", "branches.name as branch_name", "branches.address as branch_address",
		).
		SelectSub(open, "open_orders").
		Scope(postgis.Distance("branches.location", at).As("distance").Select).
		OrderBy("zones.fee_cents").
		OrderBy("zones.minimum_cents").
		OrderBy("open_orders").
		Scope(postgis.ByDistance("branches.location", at).OrderBy).
		Get[Offer](ctx)
	if err != nil {
		return nil, err
	}

	offers := []Offer{}
	seen := map[int64]bool{}
	for _, offer := range found {
		if !seen[offer.BranchID] {
			seen[offer.BranchID] = true
			offers = append(offers, offer)
		}
	}

	return offers, nil
}

type NearbyBranch struct {
	models.Branch
	// Distance is in metres.
	Distance float64 `json:"distance"`
}

// NearestBranches returns the branches closest to a place, to collect from.
func NearestBranches(ctx context.Context, at At, n int) ([]NearbyBranch, error) {
	nearest := model.Query[models.Branch]().Scope(postgis.Nearest("location", at, n).OrderBy)

	return postgis.Select(nearest, postgis.Distance("location", at).As("distance")).Get[NearbyBranch](ctx)
}

// RecordLookup remembers that someone asked for delivery near a place. It
// rounds the place to about 100 metres, so that it doesn't identify a home.
func RecordLookup(ctx context.Context, at postgis.Point) error {
	round := func(degrees float64) float64 { return math.Round(degrees*1000) / 1000 }
	rounded := postgis.NewPoint(round(at.X), round(at.Y))

	return model.Create(ctx, &models.Lookup{Location: postgis.NewGeography(rounded)})
}

// Unserved keeps the lookups that no zone covers today.
func Unserved(q *db.Query) *db.Query {
	return q.WhereNotExists(db.Table("zones").
		Scope(postgis.Covers("zones.area", postgis.Col("lookups.location")).Where))
}

// ZoneMap returns every zone as GeoJSON.
func ZoneMap(ctx context.Context) (any, error) {
	return postgis.FeatureCollection{
		Geometry:   "area",
		ID:         "id",
		Properties: []string{"name", "branch_id", "fee_cents"},
	}.Render(ctx, db.Table("zones").OrderByDesc("fee_cents"))
}
