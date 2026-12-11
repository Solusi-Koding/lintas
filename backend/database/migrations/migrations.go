package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_pools_fleet_and_routes", Run: createPoolsFleetAndRoutesTables},
	{Name: "0001_01_01_000003_create_schedules_bookings_and_finance", Run: createSchedulesBookingsAndFinanceTables},
	{Name: "0001_01_01_000004_add_logo_url_to_company_settings", Run: addLogoURLToCompanySettings},
	{Name: "0001_01_01_000005_add_logo_in_docs_to_company_settings", Run: addLogoInDocsToCompanySettings},
}
