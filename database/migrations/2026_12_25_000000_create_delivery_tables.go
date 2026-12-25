package migrations

import (
	"context"

	"github.com/muimsd/laravel-postgis-go/postgis"
	"go.laravel.com/schema"
)

func createBranchesTable(ctx context.Context) error {
	if err := postgis.EnsureExtension(ctx); err != nil {
		return err
	}

	err := schema.Create(ctx, "branches", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("address")
		table.Geography("location").SpatialIndex()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return postgis.SetColumnTypes(ctx, "branches", postgis.GeographyColumn("location", postgis.TypePoint))
}

func createZonesTable(ctx context.Context) error {
	err := schema.Create(ctx, "zones", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("branch_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Integer("fee_cents")
		table.Integer("minimum_cents")
		table.Geography("area").SpatialIndex()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return postgis.SetColumnTypes(ctx, "zones", postgis.GeographyColumn("area", postgis.TypePolygon))
}

func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Integer("price_cents")
		table.Timestamps()
	})
}

func createOrdersTable(ctx context.Context) error {
	err := schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.ID()
		table.String("token").Unique()
		table.ForeignID("branch_id").Constrained().RestrictOnDelete()
		// An order outlives its zone, and keeps the fee it was placed with.
		table.ForeignID("zone_id").Nullable().Constrained().NullOnDelete()
		table.String("status").Index()
		table.String("name")
		table.String("phone")
		table.String("address")
		table.Integer("subtotal_cents")
		table.Integer("fee_cents")
		table.Geography("location").SpatialIndex()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "order_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Integer("price_cents")
		table.Integer("quantity")
	})
	if err != nil {
		return err
	}

	return postgis.SetColumnTypes(ctx, "orders", postgis.GeographyColumn("location", postgis.TypePoint))
}

func createLookupsTable(ctx context.Context) error {
	err := schema.Create(ctx, "lookups", func(table *schema.Blueprint) {
		table.ID()
		table.Geography("location").SpatialIndex()
		table.Timestamp("created_at").Index()
	})
	if err != nil {
		return err
	}
	if err := postgis.SetColumnTypes(ctx, "lookups", postgis.GeographyColumn("location", postgis.TypePoint)); err != nil {
		return err
	}

	// The demand map reads this table as tiles.
	return postgis.CreateBoundsIndex(ctx, "lookups", "location")
}
