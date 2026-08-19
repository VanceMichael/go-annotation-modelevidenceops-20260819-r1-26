package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/casefile"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type CaseFileRepository struct{ records *store.Repository }

func NewCaseFileRepository(database *store.Database) (*CaseFileRepository, error) {
	records, err := store.NewRepository(database, "cases")
	if err != nil {
		return nil, err
	}
	return &CaseFileRepository{records: records}, nil
}
func (repository *CaseFileRepository) Create(ctx context.Context, value casefile.CaseFile) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "casefile.repository.create", "encode CaseFile", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *CaseFileRepository) Get(ctx context.Context, tenant, id string) (casefile.CaseFile, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return casefile.CaseFile{}, err
	}
	var value casefile.CaseFile
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return casefile.CaseFile{}, fault.Wrap(fault.CodeInternal, "casefile.repository.get", "decode CaseFile", err)
	}
	return value.Clone(), nil
}
func (repository *CaseFileRepository) Update(ctx context.Context, value casefile.CaseFile, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "casefile.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *CaseFileRepository) Transition(ctx context.Context, tenant, id string, next casefile.Status, expected int64, now time.Time) (casefile.CaseFile, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return casefile.CaseFile{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return casefile.CaseFile{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return casefile.CaseFile{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return casefile.CaseFile{}, err
	}
	return changed, nil
}
