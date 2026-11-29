package migrations

import (
	"strings"
	"testing"
)

func TestInitialMigrationContract(t *testing.T) {
	body, err := Files.ReadFile("0001_init.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := strings.ToLower(string(body))
	for _, required := range []string{
		"hours_wk integer not null default 0 check (hours_wk between 0 and 168)",
		"deadline text not null default ''",
		"needs_me text not null default ''",
		"slug text not null references project(slug) on delete cascade",
		"create table oauth_client",
		"create table oauth_code",
		"create table oauth_token",
		"hash bytea primary key",
		"code_challenge text not null",
		"scope text not null",
		"create index oauth_token_family_idx on oauth_token(family)",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("migration missing %q", required)
		}
	}
	for _, forbidden := range []string{
		"create table client",
		"create table code",
		"create table token",
		"project_slug",
		"fetched_at",
	} {
		if strings.Contains(sql, forbidden) {
			t.Errorf("migration retains obsolete schema %q", forbidden)
		}
	}
	codeStart := strings.Index(sql, "create table oauth_code")
	if codeStart >= 0 {
		codeEnd := strings.Index(sql[codeStart:], ");")
		if codeEnd >= 0 && strings.Contains(sql[codeStart:codeStart+codeEnd], "family") {
			t.Error("oauth_code must not contain a family column")
		}
	}
}

func TestAdminSessionMigrationStoresHashesOnly(t *testing.T) {
	body, err := Files.ReadFile("0002_admin_session.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := strings.ToLower(string(body))
	for _, required := range []string{
		"create table admin_session",
		"hash bytea primary key check (octet_length(hash) = 32)",
		"csrf_token text not null",
		"created_at timestamptz not null default now()",
		"expires_at timestamptz not null",
		"last_seen_at timestamptz not null default now()",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("admin session migration missing %q", required)
		}
	}
	for _, forbidden := range []string{"session_id", "password", "token bytea", "secret"} {
		if strings.Contains(sql, forbidden) {
			t.Errorf("admin session migration stores raw credential column %q", forbidden)
		}
	}
	entries, err := Files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if len(names) != 26 || names[0] != "0001_init.sql" || names[1] != "0002_admin_session.sql" || names[2] != "0003_admin_events.sql" || names[3] != "0004_calendar.sql" || names[4] != "0005_handoffs.sql" || names[5] != "0006_device_auth.sql" || names[6] != "0007_glass.sql" || names[7] != "0008_entry_meta.sql" || names[8] != "0009_entry_insights.sql" || names[9] != "0010_insight_fixes.sql" || names[10] != "0011_focus_metadata.sql" || names[11] != "0012_trash_and_undo.sql" || names[12] != "0013_label_overrides.sql" || names[13] != "0014_worker_problem.sql" || names[14] != "0015_read_all.sql" || names[15] != "0016_threads_and_history.sql" || names[16] != "0017_oauth_password.sql" || names[17] != "0018_research.sql" || names[18] != "0019_api_keys.sql" || names[19] != "0020_research_continuation.sql" || names[20] != "0021_research_until_done.sql" || names[21] != "0022_research_publication.sql" || names[22] != "0023_research_files.sql" || names[23] != "0024_project_repos.sql" || names[24] != "0025_passkeys.sql" || names[25] != "0026_research_claim_receipts.sql" {
		t.Fatalf("migration files = %v, want strictly numbered sequence", names)
	}
}

func TestAdminEventsMigrationCoversEveryLiveSurface(t *testing.T) {
	body, err := Files.ReadFile("0003_admin_events.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := strings.ToLower(string(body))
	for _, required := range []string{"ledger_admin_event", "'project'", "'entry'", "'oauth_client'", "'oauth_token'", "'chunk'", "'admin_session'", "after update of kind, redirect_uris, name", "for each statement"} {
		if !strings.Contains(sql, required) {
			t.Errorf("admin events migration missing %q", required)
		}
	}
}

func TestCalendarMigrationStoresEncryptedCredential(t *testing.T) {
	body, err := Files.ReadFile("0004_calendar.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := strings.ToLower(string(body))
	for _, required := range []string{"create table calendar_account", "password_ciphertext bytea", "selected_calendars text[]", "notify_admin_event('calendar')"} {
		if !strings.Contains(sql, required) {
			t.Errorf("calendar migration missing %q", required)
		}
	}
	if strings.Contains(sql, "password text") {
		t.Error("calendar migration must not store a plaintext password")
	}
}

func TestHandoffMigrationEnforcesMessagesAndFiles(t *testing.T) {
	body, err := Files.ReadFile("0005_handoffs.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := strings.ToLower(string(body))
	for _, required := range []string{
		"create table handoff",
		"create table handoff_message",
		"create table handoff_file",
		"work_state text not null",
		"octet_length(data) = size_bytes",
		"notify_admin_event('handoff')",
		"notify_admin_event('handoff_message')",
		"notify_admin_event('handoff_file')",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("handoff migration missing %q", required)
		}
	}
}

func TestGlassMigrationOrdersChangesAndIsolatesReaders(t *testing.T) {
	body, err := Files.ReadFile("0007_glass.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := strings.ToLower(string(body))
	for _, required := range []string{
		"lock table entry in share row exclusive mode",
		"create table entry_write_receipt",
		"primary key (client_id, request_id)",
		"octet_length(payload_hash) = 32",
		"create table entry_change",
		"pg_advisory_xact_lock(7103376)",
		"after insert on entry",
		"create table glass_reader",
		"delivered >= checkpoint",
		"primary key(client_id, reader)",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("glass migration missing %q", required)
		}
	}
}

func TestPasskeyMigrationStoresOnlyPublicMaterial(t *testing.T) {
	body, err := Files.ReadFile("0025_passkeys.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := strings.ToLower(string(body))
	for _, required := range []string{
		"create table owner_passkey",
		"credential_id bytea not null unique",
		"public_key bytea not null",
		"notify_admin_event('owner_passkey')",
		"create table owner_webauthn_challenge",
		"hash bytea primary key check (octet_length(hash) = 32)",
		"references admin_session(hash) on delete cascade",
		"add column public_id uuid not null default gen_random_uuid() unique",
		"add column remember boolean not null default false",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("passkey migration missing %q", required)
		}
	}
	for _, forbidden := range []string{"private", "secret", "plaintext"} {
		if strings.Contains(sql, forbidden) {
			t.Errorf("passkey migration stores %q", forbidden)
		}
	}
}
