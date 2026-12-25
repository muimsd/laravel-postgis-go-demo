package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_25_000000_create_branches_table", Run: createBranchesTable},
	{Name: "2026_12_25_000001_create_zones_table", Run: createZonesTable},
	{Name: "2026_12_25_000002_create_products_table", Run: createProductsTable},
	{Name: "2026_12_25_000003_create_orders_table", Run: createOrdersTable},
	{Name: "2026_12_25_000004_create_lookups_table", Run: createLookupsTable},
}
