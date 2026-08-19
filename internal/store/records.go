package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"modelevidenceops/internal/fault"
)

type Record struct {
	ID, TenantID, Status string
	Version              int64
	Data                 json.RawMessage
}
type Repository struct {
	db    *Database
	table string
}

var allowedTables = map[string]bool{"cases": true, "artifacts": true, "artifactversions": true, "custodies": true, "seals": true, "legalholds": true, "examiners": true, "examinations": true, "findings": true, "disclosures": true, "courtrequests": true, "retentions": true, "audits": true, "outboxs": true, "idempotencies": true, "reviews": true}

func NewRepository(db *Database, table string) (*Repository, error) {
	if !allowedTables[table] {
		return nil, fault.New(fault.CodeInvalid, "store.repository", "table is not allowed")
	}
	return &Repository{db: db, table: table}, nil
}
func (r *Repository) Create(ctx context.Context, record Record) error {
	if record.ID == "" || record.TenantID == "" || record.Status == "" || record.Version < 1 {
		return fault.New(fault.CodeInvalid, "store.create", "record identity is invalid")
	}
	query := fmt.Sprintf("INSERT INTO %s(id,tenant_id,data_json,status,version,created_at,updated_at) VALUES(?,?,?,?,?,strftime('%%Y-%%m-%%dT%%H:%%M:%%fZ','now'),strftime('%%Y-%%m-%%dT%%H:%%M:%%fZ','now'))", r.table)
	if _, err := r.db.db.ExecContext(ctx, query, record.ID, record.TenantID, []byte(record.Data), record.Status, record.Version); err != nil {
		return fault.Wrap(fault.CodeConflict, "store.create", "record already exists", err)
	}
	return nil
}
func (r *Repository) Get(ctx context.Context, tenant, id string) (Record, error) {
	query := fmt.Sprintf("SELECT data_json,status,version FROM %s WHERE tenant_id=? AND id=?", r.table)
	var raw []byte
	record := Record{ID: id, TenantID: tenant}
	if err := r.db.db.QueryRowContext(ctx, query, tenant, id).Scan(&raw, &record.Status, &record.Version); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Record{}, fault.New(fault.CodeNotFound, "store.get", "record was not found")
		}
		return Record{}, err
	}
	record.Data = append([]byte(nil), raw...)
	return record, nil
}
func (r *Repository) Update(ctx context.Context, record Record, expected int64) error {
	query := fmt.Sprintf("UPDATE %s SET data_json=?,status=?,version=?,updated_at=strftime('%%Y-%%m-%%dT%%H:%%M:%%fZ','now') WHERE tenant_id=? AND id=? AND version=?", r.table)
	result, err := r.db.db.ExecContext(ctx, query, []byte(record.Data), record.Status, record.Version, record.TenantID, record.ID, expected)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		return fault.New(fault.CodeConflict, "store.update", "record version changed")
	}
	return nil
}
