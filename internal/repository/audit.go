package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/audit"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type AuditEventRepository struct{ records *store.Repository }

func NewAuditEventRepository(database *store.Database) (*AuditEventRepository, error) {
	records, err := store.NewRepository(database, "audits")
	if err != nil {
		return nil, err
	}
	return &AuditEventRepository{records: records}, nil
}
func (repository *AuditEventRepository) Create(ctx context.Context, value audit.AuditEvent) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "audit.repository.create", "encode AuditEvent", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *AuditEventRepository) Get(ctx context.Context, tenant, id string) (audit.AuditEvent, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return audit.AuditEvent{}, err
	}
	var value audit.AuditEvent
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return audit.AuditEvent{}, fault.Wrap(fault.CodeInternal, "audit.repository.get", "decode AuditEvent", err)
	}
	return value.Clone(), nil
}
func (repository *AuditEventRepository) Update(ctx context.Context, value audit.AuditEvent, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "audit.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *AuditEventRepository) Transition(ctx context.Context, tenant, id string, next audit.Status, expected int64, now time.Time) (audit.AuditEvent, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return audit.AuditEvent{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return audit.AuditEvent{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return audit.AuditEvent{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return audit.AuditEvent{}, err
	}
	return changed, nil
}
