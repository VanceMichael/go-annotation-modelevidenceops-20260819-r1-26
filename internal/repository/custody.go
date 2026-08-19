package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/custody"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type CustodyTransferRepository struct{ records *store.Repository }

func NewCustodyTransferRepository(database *store.Database) (*CustodyTransferRepository, error) {
	records, err := store.NewRepository(database, "custodies")
	if err != nil {
		return nil, err
	}
	return &CustodyTransferRepository{records: records}, nil
}
func (repository *CustodyTransferRepository) Create(ctx context.Context, value custody.CustodyTransfer) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "custody.repository.create", "encode CustodyTransfer", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *CustodyTransferRepository) Get(ctx context.Context, tenant, id string) (custody.CustodyTransfer, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return custody.CustodyTransfer{}, err
	}
	var value custody.CustodyTransfer
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return custody.CustodyTransfer{}, fault.Wrap(fault.CodeInternal, "custody.repository.get", "decode CustodyTransfer", err)
	}
	return value.Clone(), nil
}
func (repository *CustodyTransferRepository) Update(ctx context.Context, value custody.CustodyTransfer, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "custody.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *CustodyTransferRepository) Transition(ctx context.Context, tenant, id string, next custody.Status, expected int64, now time.Time) (custody.CustodyTransfer, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return custody.CustodyTransfer{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return custody.CustodyTransfer{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return custody.CustodyTransfer{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return custody.CustodyTransfer{}, err
	}
	return changed, nil
}
