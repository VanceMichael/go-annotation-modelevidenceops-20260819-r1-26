package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/idempotency"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type IdempotencyKeyRepository struct{ records *store.Repository }

func NewIdempotencyKeyRepository(database *store.Database) (*IdempotencyKeyRepository, error) {
	records, err := store.NewRepository(database, "idempotencies")
	if err != nil {
		return nil, err
	}
	return &IdempotencyKeyRepository{records: records}, nil
}
func (repository *IdempotencyKeyRepository) Create(ctx context.Context, value idempotency.IdempotencyKey) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "idempotency.repository.create", "encode IdempotencyKey", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *IdempotencyKeyRepository) Get(ctx context.Context, tenant, id string) (idempotency.IdempotencyKey, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return idempotency.IdempotencyKey{}, err
	}
	var value idempotency.IdempotencyKey
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return idempotency.IdempotencyKey{}, fault.Wrap(fault.CodeInternal, "idempotency.repository.get", "decode IdempotencyKey", err)
	}
	return value.Clone(), nil
}
func (repository *IdempotencyKeyRepository) Update(ctx context.Context, value idempotency.IdempotencyKey, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "idempotency.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *IdempotencyKeyRepository) Transition(ctx context.Context, tenant, id string, next idempotency.Status, expected int64, now time.Time) (idempotency.IdempotencyKey, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return idempotency.IdempotencyKey{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return idempotency.IdempotencyKey{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return idempotency.IdempotencyKey{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return idempotency.IdempotencyKey{}, err
	}
	return changed, nil
}
