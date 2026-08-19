package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/retention"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type RetentionPolicyRepository struct{ records *store.Repository }

func NewRetentionPolicyRepository(database *store.Database) (*RetentionPolicyRepository, error) {
	records, err := store.NewRepository(database, "retentions")
	if err != nil {
		return nil, err
	}
	return &RetentionPolicyRepository{records: records}, nil
}
func (repository *RetentionPolicyRepository) Create(ctx context.Context, value retention.RetentionPolicy) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "retention.repository.create", "encode RetentionPolicy", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *RetentionPolicyRepository) Get(ctx context.Context, tenant, id string) (retention.RetentionPolicy, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return retention.RetentionPolicy{}, err
	}
	var value retention.RetentionPolicy
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return retention.RetentionPolicy{}, fault.Wrap(fault.CodeInternal, "retention.repository.get", "decode RetentionPolicy", err)
	}
	return value.Clone(), nil
}
func (repository *RetentionPolicyRepository) Update(ctx context.Context, value retention.RetentionPolicy, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "retention.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *RetentionPolicyRepository) Transition(ctx context.Context, tenant, id string, next retention.Status, expected int64, now time.Time) (retention.RetentionPolicy, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return retention.RetentionPolicy{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return retention.RetentionPolicy{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return retention.RetentionPolicy{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return retention.RetentionPolicy{}, err
	}
	return changed, nil
}
