package usecase

import (
	"context"
	"modelevidenceops/internal/domain/examiner"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type ExaminerService struct {
	repository *repository.ExaminerRepository
	now        func() time.Time
}

func NewExaminerService(repository *repository.ExaminerRepository, now func() time.Time) *ExaminerService {
	if now == nil {
		now = time.Now
	}
	return &ExaminerService{repository: repository, now: now}
}

type CreateExaminerInput struct {
	ID, TenantID, LicenseNumber, Organization string
	Labels                                    map[string]string
}

func (service *ExaminerService) Create(ctx context.Context, input CreateExaminerInput) (examiner.Examiner, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return examiner.Examiner{}, fault.New(fault.CodeInvalid, "examiner.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := examiner.Examiner{ID: input.ID, TenantID: input.TenantID, LicenseNumber: input.LicenseNumber, Organization: input.Organization, Status: examiner.StatusPending, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return examiner.Examiner{}, err
	}
	return value.Clone(), nil
}
func (service *ExaminerService) Advance(ctx context.Context, tenant, id string, next examiner.Status, expected int64) (examiner.Examiner, error) {
	select {
	case <-ctx.Done():
		return examiner.Examiner{}, fault.Wrap(fault.CodeCanceled, "examiner.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *ExaminerService) Get(ctx context.Context, tenant, id string) (examiner.Examiner, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return examiner.Examiner{}, fault.New(fault.CodeInvalid, "examiner.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
