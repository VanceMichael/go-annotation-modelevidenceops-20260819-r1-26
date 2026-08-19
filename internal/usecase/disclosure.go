package usecase

import (
	"context"
	"modelevidenceops/internal/domain/disclosure"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type DisclosurePackageService struct {
	repository *repository.DisclosurePackageRepository
	now        func() time.Time
}

func NewDisclosurePackageService(repository *repository.DisclosurePackageRepository, now func() time.Time) *DisclosurePackageService {
	if now == nil {
		now = time.Now
	}
	return &DisclosurePackageService{repository: repository, now: now}
}

type CreateDisclosurePackageInput struct {
	ID, TenantID, CaseID, CourtRequestID string
	Labels                               map[string]string
}

func (service *DisclosurePackageService) Create(ctx context.Context, input CreateDisclosurePackageInput) (disclosure.DisclosurePackage, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return disclosure.DisclosurePackage{}, fault.New(fault.CodeInvalid, "disclosure.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := disclosure.DisclosurePackage{ID: input.ID, TenantID: input.TenantID, CaseID: input.CaseID, CourtRequestID: input.CourtRequestID, Status: disclosure.StatusDraft, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return disclosure.DisclosurePackage{}, err
	}
	return value.Clone(), nil
}
func (service *DisclosurePackageService) Advance(ctx context.Context, tenant, id string, next disclosure.Status, expected int64) (disclosure.DisclosurePackage, error) {
	select {
	case <-ctx.Done():
		return disclosure.DisclosurePackage{}, fault.Wrap(fault.CodeCanceled, "disclosure.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *DisclosurePackageService) Get(ctx context.Context, tenant, id string) (disclosure.DisclosurePackage, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return disclosure.DisclosurePackage{}, fault.New(fault.CodeInvalid, "disclosure.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
