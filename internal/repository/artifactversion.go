package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/artifactversion"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type ArtifactVersionRepository struct{ records *store.Repository }

func NewArtifactVersionRepository(database *store.Database) (*ArtifactVersionRepository, error) {
	records, err := store.NewRepository(database, "artifactversions")
	if err != nil {
		return nil, err
	}
	return &ArtifactVersionRepository{records: records}, nil
}
func (repository *ArtifactVersionRepository) Create(ctx context.Context, value artifactversion.ArtifactVersion) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "artifactversion.repository.create", "encode ArtifactVersion", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *ArtifactVersionRepository) Get(ctx context.Context, tenant, id string) (artifactversion.ArtifactVersion, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return artifactversion.ArtifactVersion{}, err
	}
	var value artifactversion.ArtifactVersion
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return artifactversion.ArtifactVersion{}, fault.Wrap(fault.CodeInternal, "artifactversion.repository.get", "decode ArtifactVersion", err)
	}
	return value.Clone(), nil
}
func (repository *ArtifactVersionRepository) Update(ctx context.Context, value artifactversion.ArtifactVersion, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "artifactversion.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *ArtifactVersionRepository) Transition(ctx context.Context, tenant, id string, next artifactversion.Status, expected int64, now time.Time) (artifactversion.ArtifactVersion, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return artifactversion.ArtifactVersion{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return artifactversion.ArtifactVersion{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return artifactversion.ArtifactVersion{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return artifactversion.ArtifactVersion{}, err
	}
	return changed, nil
}
