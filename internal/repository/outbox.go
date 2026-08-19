package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/outbox"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type OutboxJobRepository struct{ records *store.Repository }

func NewOutboxJobRepository(database *store.Database) (*OutboxJobRepository, error) {
	records, err := store.NewRepository(database, "outboxes")
	if err != nil {
		return nil, err
	}
	return &OutboxJobRepository{records: records}, nil
}
func (repository *OutboxJobRepository) Create(ctx context.Context, value outbox.OutboxJob) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "outbox.repository.create", "encode OutboxJob", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *OutboxJobRepository) Get(ctx context.Context, tenant, id string) (outbox.OutboxJob, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return outbox.OutboxJob{}, err
	}
	var value outbox.OutboxJob
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return outbox.OutboxJob{}, fault.Wrap(fault.CodeInternal, "outbox.repository.get", "decode OutboxJob", err)
	}
	return value.Clone(), nil
}
func (repository *OutboxJobRepository) Update(ctx context.Context, value outbox.OutboxJob, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "outbox.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *OutboxJobRepository) Transition(ctx context.Context, tenant, id string, next outbox.Status, expected int64, now time.Time) (outbox.OutboxJob, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return outbox.OutboxJob{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return outbox.OutboxJob{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return outbox.OutboxJob{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return outbox.OutboxJob{}, err
	}
	return changed, nil
}
