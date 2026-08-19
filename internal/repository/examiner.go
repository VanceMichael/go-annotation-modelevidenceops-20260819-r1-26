package repository

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/domain/examiner"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/store"
	"time"
)

type ExaminerRepository struct{ records *store.Repository }

func NewExaminerRepository(database *store.Database) (*ExaminerRepository, error) {
	records, err := store.NewRepository(database, "examiners")
	if err != nil {
		return nil, err
	}
	return &ExaminerRepository{records: records}, nil
}
func (repository *ExaminerRepository) Create(ctx context.Context, value examiner.Examiner) error {
	if err := value.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "examiner.repository.create", "encode Examiner", err)
	}
	return repository.records.Create(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw})
}
func (repository *ExaminerRepository) Get(ctx context.Context, tenant, id string) (examiner.Examiner, error) {
	record, err := repository.records.Get(ctx, tenant, id)
	if err != nil {
		return examiner.Examiner{}, err
	}
	var value examiner.Examiner
	if err = json.Unmarshal(record.Data, &value); err != nil {
		return examiner.Examiner{}, fault.Wrap(fault.CodeInternal, "examiner.repository.get", "decode Examiner", err)
	}
	return value.Clone(), nil
}
func (repository *ExaminerRepository) Update(ctx context.Context, value examiner.Examiner, expected int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	if value.Version != expected+1 {
		return fault.New(fault.CodeInvalid, "examiner.repository.update", "new version must follow expected version")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return repository.records.Update(ctx, store.Record{ID: value.ID, TenantID: value.TenantID, Status: string(value.Status), Version: value.Version, Data: raw}, expected)
}
func (repository *ExaminerRepository) Transition(ctx context.Context, tenant, id string, next examiner.Status, expected int64, now time.Time) (examiner.Examiner, error) {
	value, err := repository.Get(ctx, tenant, id)
	if err != nil {
		return examiner.Examiner{}, err
	}
	if err = value.CheckVersion(expected); err != nil {
		return examiner.Examiner{}, err
	}
	changed, err := value.Transition(next, now)
	if err != nil {
		return examiner.Examiner{}, err
	}
	if err = repository.Update(ctx, changed, expected); err != nil {
		return examiner.Examiner{}, err
	}
	return changed, nil
}
