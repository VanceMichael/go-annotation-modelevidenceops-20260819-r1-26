package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/courtrequest"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type CourtRequestRepository struct{ records *store.Repository }

func NewCourtRequestRepository(database *store.Database) (*CourtRequestRepository, error) {
	records, err := store.NewRepository(database, "courtrequests")
	if err != nil {
		return nil, err
	}
	return &CourtRequestRepository{records: records}, nil
}
func (repository *CourtRequestRepository) Create(ctx context.Context, value courtrequest.CourtRequest) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "courtrequest.repository.create", "encode CourtRequest", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *CourtRequestRepository) Get(ctx context.Context, tenant, id string) (courtrequest.CourtRequest, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return courtrequest.CourtRequest{}, err
	}
	var value courtrequest.CourtRequest
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return courtrequest.CourtRequest{}, fault.Wrap(fault.CodeInternal, "courtrequest.repository.get", "decode CourtRequest", err)
	}
	return value.Clone(), nil
}
func (repository *CourtRequestRepository) Update(ctx context.Context, value courtrequest.CourtRequest, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "courtrequest.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *CourtRequestRepository) Transition(ctx context.Context, tenant, id string, next courtrequest.Status, expected int64, now time.Time) (courtrequest.CourtRequest, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return courtrequest.CourtRequest{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return courtrequest.CourtRequest{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return courtrequest.CourtRequest{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return courtrequest.CourtRequest{}, err
	}
	return changed, nil
}
