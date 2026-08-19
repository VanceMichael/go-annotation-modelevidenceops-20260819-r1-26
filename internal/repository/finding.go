package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/finding"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type FindingRepository struct{ records *store.Repository }

func NewFindingRepository(database *store.Database) (*FindingRepository, error) {
	records, err := store.NewRepository(database, "findings")
	if err != nil {
		return nil, err
	}
	return &FindingRepository{records: records}, nil
}
func (repository *FindingRepository) Create(ctx context.Context, value finding.Finding) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "finding.repository.create", "encode Finding", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *FindingRepository) Get(ctx context.Context, tenant, id string) (finding.Finding, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return finding.Finding{}, err
	}
	var value finding.Finding
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return finding.Finding{}, fault.Wrap(fault.CodeInternal, "finding.repository.get", "decode Finding", err)
	}
	return value.Clone(), nil
}
func (repository *FindingRepository) Update(ctx context.Context, value finding.Finding, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "finding.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *FindingRepository) Transition(ctx context.Context, tenant, id string, next finding.Status, expected int64, now time.Time) (finding.Finding, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return finding.Finding{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return finding.Finding{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return finding.Finding{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return finding.Finding{}, err
	}
	return changed, nil
}
