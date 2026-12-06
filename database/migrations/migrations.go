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
	{Name: "2026_12_06_032330_change_activity_log_subject_id_to_string", Run: changeActivityLogSubjectIdToString},
	{Name: "2026_12_06_035856_add_type_and_public_to_settings_table", Run: addTypeAndPublicToSettingsTable},
	{Name: "2026_12_06_041136_create_notifications_table", Run: createNotificationsTable},
	{Name: "2026_12_06_042222_create_personal_access_tokens_table", Run: createPersonalAccessTokensTable},
	{Name: "2026_12_06_042825_add_social_login_to_users_table", Run: addSocialLoginToUsersTable},
	{Name: "2026_12_06_043002_create_features_table", Run: createFeaturesTable},
}
