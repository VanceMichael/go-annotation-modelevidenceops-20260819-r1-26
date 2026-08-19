package store

import (
	"context"
	"database/sql"
	"fmt"
)

type migration struct {
	version    int
	statements []string
}

var migrations = []migration{
	{1, []string{
		"CREATE TABLE IF NOT EXISTS schema_migrations(version INTEGER PRIMARY KEY,applied_at TEXT NOT NULL)",
		"CREATE TABLE IF NOT EXISTS cases(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_cases_scope ON cases(tenant_id,status,updated_at)",
		"CREATE TABLE IF NOT EXISTS artifacts(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_artifacts_scope ON artifacts(tenant_id,status,updated_at)",
		"CREATE TABLE IF NOT EXISTS artifactversions(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_artifactversions_scope ON artifactversions(tenant_id,status,updated_at)",
		"CREATE TABLE IF NOT EXISTS custodies(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_custodies_scope ON custodies(tenant_id,status,updated_at)",
		"CREATE TABLE IF NOT EXISTS seals(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_seals_scope ON seals(tenant_id,status,updated_at)",
		"CREATE TABLE IF NOT EXISTS legalholds(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_legalholds_scope ON legalholds(tenant_id,status,updated_at)",
		"CREATE TABLE IF NOT EXISTS examiners(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_examiners_scope ON examiners(tenant_id,status,updated_at)",
		"CREATE TABLE IF NOT EXISTS examinations(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_examinations_scope ON examinations(tenant_id,status,updated_at)",
		"CREATE TABLE IF NOT EXISTS findings(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_findings_scope ON findings(tenant_id,status,updated_at)",
		"CREATE TABLE IF NOT EXISTS disclosures(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_disclosures_scope ON disclosures(tenant_id,status,updated_at)",
		"CREATE TABLE IF NOT EXISTS courtrequests(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_courtrequests_scope ON courtrequests(tenant_id,status,updated_at)",
		"CREATE TABLE IF NOT EXISTS retentions(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_retentions_scope ON retentions(tenant_id,status,updated_at)",
		"CREATE TABLE IF NOT EXISTS audits(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_audits_scope ON audits(tenant_id,status,updated_at)",
		"CREATE TABLE IF NOT EXISTS outboxs(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_outboxs_scope ON outboxs(tenant_id,status,updated_at)",
		"CREATE TABLE IF NOT EXISTS idempotencies(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_idempotencies_scope ON idempotencies(tenant_id,status,updated_at)",
		"CREATE TABLE IF NOT EXISTS reviews(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,data_json TEXT NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
		"CREATE INDEX IF NOT EXISTS idx_reviews_scope ON reviews(tenant_id,status,updated_at)",
	}},
	{2, []string{
		"CREATE TABLE IF NOT EXISTS custody_chain(id INTEGER PRIMARY KEY AUTOINCREMENT,tenant_id TEXT NOT NULL,case_id TEXT NOT NULL,artifact_id TEXT NOT NULL,previous_hash TEXT NOT NULL,event_hash TEXT NOT NULL UNIQUE,actor_id TEXT NOT NULL,occurred_at TEXT NOT NULL)",
		"CREATE TABLE IF NOT EXISTS case_artifacts(tenant_id TEXT NOT NULL,case_id TEXT NOT NULL,artifact_id TEXT NOT NULL,relationship TEXT NOT NULL,created_at TEXT NOT NULL,PRIMARY KEY(tenant_id,case_id,artifact_id,relationship))",
		"CREATE TABLE IF NOT EXISTS review_members(tenant_id TEXT NOT NULL,object_id TEXT NOT NULL,reviewer_id TEXT NOT NULL,role TEXT NOT NULL,decision TEXT NOT NULL,created_at TEXT NOT NULL,PRIMARY KEY(tenant_id,object_id,reviewer_id,role))",
		"CREATE TABLE IF NOT EXISTS disclosure_items(tenant_id TEXT NOT NULL,package_id TEXT NOT NULL,artifact_id TEXT NOT NULL,finding_id TEXT NOT NULL,redaction_hash TEXT NOT NULL,created_at TEXT NOT NULL,PRIMARY KEY(tenant_id,package_id,artifact_id,finding_id))",
	}},
}

func (d *Database) Migrate(ctx context.Context) error {
	if _, err := d.db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations(version INTEGER PRIMARY KEY,applied_at TEXT NOT NULL)"); err != nil {
		return err
	}
	return d.WithTx(ctx, func(tx *sql.Tx) error {
		for _, m := range migrations {
			var count int
			if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version=?", m.version).Scan(&count); err != nil {
				return err
			}
			if count > 0 {
				continue
			}
			for _, statement := range m.statements {
				if _, err := tx.ExecContext(ctx, statement); err != nil {
					return fmt.Errorf("migration %d: %w", m.version, err)
				}
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version,applied_at) VALUES(?,strftime('%Y-%m-%dT%H:%M:%fZ','now'))", m.version); err != nil {
				return err
			}
		}
		return nil
	})
}
