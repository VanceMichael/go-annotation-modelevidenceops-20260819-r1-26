package usecase

import (
	"context"
	"modelevidenceops/internal/domain/finding"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type FindingService struct {
	repository *repository.FindingRepository
	now        func() time.Time
}

func NewFindingService(repository *repository.FindingRepository, now func() time.Time) *FindingService {
	if now == nil {
		now = time.Now
	}
	return &FindingService{repository: repository, now: now}
}

type CreateFindingInput struct {
	ID, TenantID, JobID, FindingType string
	Labels                           map[string]string
}

func (service *FindingService) Create(ctx context.Context, input CreateFindingInput) (finding.Finding, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return finding.Finding{}, fault.New(fault.CodeInvalid, "finding.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := finding.Finding{ID: input.ID, TenantID: input.TenantID, JobID: input.JobID, FindingType: input.FindingType, Status: finding.StatusDraft, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return finding.Finding{}, err
	}
	return value.Clone(), nil
}
func (service *FindingService) Advance(ctx context.Context, tenant, id string, next finding.Status, expected int64) (finding.Finding, error) {
	select {
	case <-ctx.Done():
		return finding.Finding{}, fault.Wrap(fault.CodeCanceled, "finding.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *FindingService) Get(ctx context.Context, tenant, id string) (finding.Finding, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return finding.Finding{}, fault.New(fault.CodeInvalid, "finding.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
