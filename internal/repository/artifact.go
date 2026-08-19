package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/artifact"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type ModelArtifactRepository struct{ records *store.Repository }

func NewModelArtifactRepository(database *store.Database) (*ModelArtifactRepository, error) {
	records, err := store.NewRepository(database, "artifacts")
	if err != nil {
		return nil, err
	}
	return &ModelArtifactRepository{records: records}, nil
}
func (repository *ModelArtifactRepository) Create(ctx context.Context, value artifact.ModelArtifact) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "artifact.repository.create", "encode ModelArtifact", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *ModelArtifactRepository) Get(ctx context.Context, tenant, id string) (artifact.ModelArtifact, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return artifact.ModelArtifact{}, err
	}
	var value artifact.ModelArtifact
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return artifact.ModelArtifact{}, fault.Wrap(fault.CodeInternal, "artifact.repository.get", "decode ModelArtifact", err)
	}
	return value.Clone(), nil
}
func (repository *ModelArtifactRepository) Update(ctx context.Context, value artifact.ModelArtifact, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "artifact.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *ModelArtifactRepository) Transition(ctx context.Context, tenant, id string, next artifact.Status, expected int64, now time.Time) (artifact.ModelArtifact, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return artifact.ModelArtifact{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return artifact.ModelArtifact{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return artifact.ModelArtifact{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return artifact.ModelArtifact{}, err
	}
	return changed, nil
}
