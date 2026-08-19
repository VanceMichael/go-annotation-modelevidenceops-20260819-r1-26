package usecase

import (
	"context"
	"modelevidenceops/internal/domain/legalhold"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type LegalHoldService struct {
	repository *repository.LegalHoldRepository
	now        func() time.Time
}

func NewLegalHoldService(repository *repository.LegalHoldRepository, now func() time.Time) *LegalHoldService {
	if now == nil {
		now = time.Now
	}
	return &LegalHoldService{repository: repository, now: now}
}

type CreateLegalHoldInput struct {
	ID, TenantID, CaseID, Authority string
	Labels                          map[string]string
}

func (service *LegalHoldService) Create(ctx context.Context, input CreateLegalHoldInput) (legalhold.LegalHold, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return legalhold.LegalHold{}, fault.New(fault.CodeInvalid, "legalhold.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := legalhold.LegalHold{ID: input.ID, TenantID: input.TenantID, CaseID: input.CaseID, Authority: input.Authority, Status: legalhold.StatusDraft, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return legalhold.LegalHold{}, err
	}
	return value.Clone(), nil
}
func (service *LegalHoldService) Advance(ctx context.Context, tenant, id string, next legalhold.Status, expected int64) (legalhold.LegalHold, error) {
	select {
	case <-ctx.Done():
		return legalhold.LegalHold{}, fault.Wrap(fault.CodeCanceled, "legalhold.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *LegalHoldService) Get(ctx context.Context, tenant, id string) (legalhold.LegalHold, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return legalhold.LegalHold{}, fault.New(fault.CodeInvalid, "legalhold.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
