package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/review"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type ReviewSignatureRepository struct{ records *store.Repository }

func NewReviewSignatureRepository(database *store.Database) (*ReviewSignatureRepository, error) {
	records, err := store.NewRepository(database, "reviews")
	if err != nil {
		return nil, err
	}
	return &ReviewSignatureRepository{records: records}, nil
}
func (repository *ReviewSignatureRepository) Create(ctx context.Context, value review.ReviewSignature) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "review.repository.create", "encode ReviewSignature", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *ReviewSignatureRepository) Get(ctx context.Context, tenant, id string) (review.ReviewSignature, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return review.ReviewSignature{}, err
	}
	var value review.ReviewSignature
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return review.ReviewSignature{}, fault.Wrap(fault.CodeInternal, "review.repository.get", "decode ReviewSignature", err)
	}
	return value.Clone(), nil
}
func (repository *ReviewSignatureRepository) Update(ctx context.Context, value review.ReviewSignature, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "review.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *ReviewSignatureRepository) Transition(ctx context.Context, tenant, id string, next review.Status, expected int64, now time.Time) (review.ReviewSignature, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return review.ReviewSignature{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return review.ReviewSignature{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return review.ReviewSignature{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return review.ReviewSignature{}, err
	}
	return changed, nil
}
