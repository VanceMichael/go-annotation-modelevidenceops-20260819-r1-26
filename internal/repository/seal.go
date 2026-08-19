package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/seal"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type EvidenceSealRepository struct{ records *store.Repository }

func NewEvidenceSealRepository(database *store.Database) (*EvidenceSealRepository, error) {
	records, err := store.NewRepository(database, "seals")
	if err != nil {
		return nil, err
	}
	return &EvidenceSealRepository{records: records}, nil
}
func (repository *EvidenceSealRepository) Create(ctx context.Context, value seal.EvidenceSeal) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "seal.repository.create", "encode EvidenceSeal", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *EvidenceSealRepository) Get(ctx context.Context, tenant, id string) (seal.EvidenceSeal, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return seal.EvidenceSeal{}, err
	}
	var value seal.EvidenceSeal
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return seal.EvidenceSeal{}, fault.Wrap(fault.CodeInternal, "seal.repository.get", "decode EvidenceSeal", err)
	}
	return value.Clone(), nil
}
func (repository *EvidenceSealRepository) Update(ctx context.Context, value seal.EvidenceSeal, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "seal.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *EvidenceSealRepository) Transition(ctx context.Context, tenant, id string, next seal.Status, expected int64, now time.Time) (seal.EvidenceSeal, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return seal.EvidenceSeal{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return seal.EvidenceSeal{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return seal.EvidenceSeal{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return seal.EvidenceSeal{}, err
	}
	return changed, nil
}
