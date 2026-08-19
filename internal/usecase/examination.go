package usecase

import (
	"context"
	"modelevidenceops/internal/domain/examination"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type ExaminationJobService struct {
	repository *repository.ExaminationJobRepository
	now        func() time.Time
}

func NewExaminationJobService(repository *repository.ExaminationJobRepository, now func() time.Time) *ExaminationJobService {
	if now == nil {
		now = time.Now
	}
	return &ExaminationJobService{repository: repository, now: now}
}

type CreateExaminationJobInput struct {
	ID, TenantID, CaseID, ArtifactID string
	Labels                           map[string]string
}

func (service *ExaminationJobService) Create(ctx context.Context, input CreateExaminationJobInput) (examination.ExaminationJob, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return examination.ExaminationJob{}, fault.New(fault.CodeInvalid, "examination.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := examination.ExaminationJob{ID: input.ID, TenantID: input.TenantID, CaseID: input.CaseID, ArtifactID: input.ArtifactID, Status: examination.StatusQueued, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return examination.ExaminationJob{}, err
	}
	return value.Clone(), nil
}
func (service *ExaminationJobService) Advance(ctx context.Context, tenant, id string, next examination.Status, expected int64) (examination.ExaminationJob, error) {
	select {
	case <-ctx.Done():
		return examination.ExaminationJob{}, fault.Wrap(fault.CodeCanceled, "examination.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *ExaminationJobService) Get(ctx context.Context, tenant, id string) (examination.ExaminationJob, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return examination.ExaminationJob{}, fault.New(fault.CodeInvalid, "examination.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
