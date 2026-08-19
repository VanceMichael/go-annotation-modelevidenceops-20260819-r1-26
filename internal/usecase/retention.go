package usecase

import (
	"context"
	"modelevidenceops/internal/domain/retention"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type RetentionPolicyService struct {
	repository *repository.RetentionPolicyRepository
	now        func() time.Time
}

func NewRetentionPolicyService(repository *repository.RetentionPolicyRepository, now func() time.Time) *RetentionPolicyService {
	if now == nil {
		now = time.Now
	}
	return &RetentionPolicyService{repository: repository, now: now}
}

type CreateRetentionPolicyInput struct {
	ID, TenantID, Jurisdiction, PolicyCode string
	Labels                                 map[string]string
}

func (service *RetentionPolicyService) Create(ctx context.Context, input CreateRetentionPolicyInput) (retention.RetentionPolicy, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return retention.RetentionPolicy{}, fault.New(fault.CodeInvalid, "retention.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := retention.RetentionPolicy{ID: input.ID, TenantID: input.TenantID, Jurisdiction: input.Jurisdiction, PolicyCode: input.PolicyCode, Status: retention.StatusDraft, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return retention.RetentionPolicy{}, err
	}
	return value.Clone(), nil
}
func (service *RetentionPolicyService) Advance(ctx context.Context, tenant, id string, next retention.Status, expected int64) (retention.RetentionPolicy, error) {
	select {
	case <-ctx.Done():
		return retention.RetentionPolicy{}, fault.Wrap(fault.CodeCanceled, "retention.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *RetentionPolicyService) Get(ctx context.Context, tenant, id string) (retention.RetentionPolicy, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return retention.RetentionPolicy{}, fault.New(fault.CodeInvalid, "retention.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
