package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/disclosure"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type DisclosurePackageRepository struct{ records *store.Repository }

func NewDisclosurePackageRepository(database *store.Database) (*DisclosurePackageRepository, error) {
	records, err := store.NewRepository(database, "disclosures")
	if err != nil {
		return nil, err
	}
	return &DisclosurePackageRepository{records: records}, nil
}
func (repository *DisclosurePackageRepository) Create(ctx context.Context, value disclosure.DisclosurePackage) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "disclosure.repository.create", "encode DisclosurePackage", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *DisclosurePackageRepository) Get(ctx context.Context, tenant, id string) (disclosure.DisclosurePackage, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return disclosure.DisclosurePackage{}, err
	}
	var value disclosure.DisclosurePackage
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return disclosure.DisclosurePackage{}, fault.Wrap(fault.CodeInternal, "disclosure.repository.get", "decode DisclosurePackage", err)
	}
	return value.Clone(), nil
}
func (repository *DisclosurePackageRepository) Update(ctx context.Context, value disclosure.DisclosurePackage, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "disclosure.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *DisclosurePackageRepository) Transition(ctx context.Context, tenant, id string, next disclosure.Status, expected int64, now time.Time) (disclosure.DisclosurePackage, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return disclosure.DisclosurePackage{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return disclosure.DisclosurePackage{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return disclosure.DisclosurePackage{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return disclosure.DisclosurePackage{}, err
	}
	return changed, nil
}
