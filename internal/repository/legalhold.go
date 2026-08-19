package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/legalhold"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type LegalHoldRepository struct{ records *store.Repository }

func NewLegalHoldRepository(database *store.Database) (*LegalHoldRepository, error) {
	records, err := store.NewRepository(database, "legalholds")
	if err != nil {
		return nil, err
	}
	return &LegalHoldRepository{records: records}, nil
}
func (repository *LegalHoldRepository) Create(ctx context.Context, value legalhold.LegalHold) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "legalhold.repository.create", "encode LegalHold", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *LegalHoldRepository) Get(ctx context.Context, tenant, id string) (legalhold.LegalHold, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return legalhold.LegalHold{}, err
	}
	var value legalhold.LegalHold
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return legalhold.LegalHold{}, fault.Wrap(fault.CodeInternal, "legalhold.repository.get", "decode LegalHold", err)
	}
	return value.Clone(), nil
}
func (repository *LegalHoldRepository) Update(ctx context.Context, value legalhold.LegalHold, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "legalhold.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *LegalHoldRepository) Transition(ctx context.Context, tenant, id string, next legalhold.Status, expected int64, now time.Time) (legalhold.LegalHold, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return legalhold.LegalHold{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return legalhold.LegalHold{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return legalhold.LegalHold{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return legalhold.LegalHold{}, err
	}
	return changed, nil
}
