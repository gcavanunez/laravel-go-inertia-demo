package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_01_01_000002_create_organizations_table", Run: createOrganizationsTable},
	{Name: "2026_01_01_000003_create_contacts_table", Run: createContactsTable},
	{Name: "2026_01_01_000005_create_notes_table", Run: createNotesTable},
	{Name: "2026_11_02_000001_create_live_votes_table", Run: createLiveVotesTable},
	{Name: "2026_11_02_000002_create_live_reactions_table", Run: createLiveReactionsTable},
	{Name: "2026_11_02_000003_create_live_ticks_table", Run: createLiveTicksTable},
}
