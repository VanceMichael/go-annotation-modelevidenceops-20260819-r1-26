package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/examination"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type ExaminationJobRepository struct{ records *store.Repository }

func NewExaminationJobRepository(database *store.Database) (*ExaminationJobRepository, error) {
	records, err := store.NewRepository(database, "examinations")
	if err != nil {
		return nil, err
	}
	return &ExaminationJobRepository{records: records}, nil
}
func (repository *ExaminationJobRepository) Create(ctx context.Context, value examination.ExaminationJob) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "examination.repository.create", "encode ExaminationJob", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *ExaminationJobRepository) Get(ctx context.Context, tenant, id string) (examination.ExaminationJob, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return examination.ExaminationJob{}, err
	}
	var value examination.ExaminationJob
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return examination.ExaminationJob{}, fault.Wrap(fault.CodeInternal, "examination.repository.get", "decode ExaminationJob", err)
	}
	return value.Clone(), nil
}
func (repository *ExaminationJobRepository) Update(ctx context.Context, value examination.ExaminationJob, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "examination.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *ExaminationJobRepository) Transition(ctx context.Context, tenant, id string, next examination.Status, expected int64, now time.Time) (examination.ExaminationJob, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return examination.ExaminationJob{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return examination.ExaminationJob{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return examination.ExaminationJob{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return examination.ExaminationJob{}, err
	}
	return changed, nil
}
