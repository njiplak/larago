package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_05_105142_create_permission_tables", Run: createPermissionTables},
	{Name: "2026_12_05_111647_add_soft_deletes_to_users_table", Run: addSoftDeletesToUsersTable},
	{Name: "2026_12_05_111652_create_activity_log_table", Run: createActivityLogTable},
	{Name: "2026_12_05_114618_add_two_factor_columns_to_users_table", Run: addTwoFactorColumnsToUsersTable},
	{Name: "2026_12_05_115420_create_settings_table", Run: createSettingsTable},
}
