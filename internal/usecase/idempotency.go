package usecase

import (
	"context"
	"modelevidenceops/internal/domain/idempotency"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type IdempotencyKeyService struct {
	repository *repository.IdempotencyKeyRepository
	now        func() time.Time
}

func NewIdempotencyKeyService(repository *repository.IdempotencyKeyRepository, now func() time.Time) *IdempotencyKeyService {
	if now == nil {
		now = time.Now
	}
	return &IdempotencyKeyService{repository: repository, now: now}
}

type CreateIdempotencyKeyInput struct {
	ID, TenantID, Scope, RequestHash string
	Labels                           map[string]string
}

func (service *IdempotencyKeyService) Create(ctx context.Context, input CreateIdempotencyKeyInput) (idempotency.IdempotencyKey, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return idempotency.IdempotencyKey{}, fault.New(fault.CodeInvalid, "idempotency.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := idempotency.IdempotencyKey{ID: input.ID, TenantID: input.TenantID, Scope: input.Scope, RequestHash: input.RequestHash, Status: idempotency.StatusReserved, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return idempotency.IdempotencyKey{}, err
	}
	return value.Clone(), nil
}
func (service *IdempotencyKeyService) Advance(ctx context.Context, tenant, id string, next idempotency.Status, expected int64) (idempotency.IdempotencyKey, error) {
	select {
	case <-ctx.Done():
		return idempotency.IdempotencyKey{}, fault.Wrap(fault.CodeCanceled, "idempotency.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *IdempotencyKeyService) Get(ctx context.Context, tenant, id string) (idempotency.IdempotencyKey, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return idempotency.IdempotencyKey{}, fault.New(fault.CodeInvalid, "idempotency.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
