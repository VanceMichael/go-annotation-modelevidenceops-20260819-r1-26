package usecase

import (
	"context"
	"modelevidenceops/internal/domain/casefile"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type CaseFileService struct {
	repository *repository.CaseFileRepository
	now        func() time.Time
}

func NewCaseFileService(repository *repository.CaseFileRepository, now func() time.Time) *CaseFileService {
	if now == nil {
		now = time.Now
	}
	return &CaseFileService{repository: repository, now: now}
}

type CreateCaseFileInput struct {
	ID, TenantID, CaseNumber, Jurisdiction string
	Labels                                 map[string]string
}

func (service *CaseFileService) Create(ctx context.Context, input CreateCaseFileInput) (casefile.CaseFile, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return casefile.CaseFile{}, fault.New(fault.CodeInvalid, "casefile.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := casefile.CaseFile{ID: input.ID, TenantID: input.TenantID, CaseNumber: input.CaseNumber, Jurisdiction: input.Jurisdiction, Status: casefile.StatusReceived, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return casefile.CaseFile{}, err
	}
	return value.Clone(), nil
}
func (service *CaseFileService) Advance(ctx context.Context, tenant, id string, next casefile.Status, expected int64) (casefile.CaseFile, error) {
	select {
	case <-ctx.Done():
		return casefile.CaseFile{}, fault.Wrap(fault.CodeCanceled, "casefile.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *CaseFileService) Get(ctx context.Context, tenant, id string) (casefile.CaseFile, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return casefile.CaseFile{}, fault.New(fault.CodeInvalid, "casefile.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
