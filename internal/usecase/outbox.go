package usecase

import (
	"context"
	"modelevidenceops/internal/domain/outbox"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type OutboxJobService struct {
	repository *repository.OutboxJobRepository
	now        func() time.Time
}

func NewOutboxJobService(repository *repository.OutboxJobRepository, now func() time.Time) *OutboxJobService {
	if now == nil {
		now = time.Now
	}
	return &OutboxJobService{repository: repository, now: now}
}

type CreateOutboxJobInput struct {
	ID, TenantID, Topic, ObjectID string
	Labels                        map[string]string
}

func (service *OutboxJobService) Create(ctx context.Context, input CreateOutboxJobInput) (outbox.OutboxJob, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return outbox.OutboxJob{}, fault.New(fault.CodeInvalid, "outbox.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := outbox.OutboxJob{ID: input.ID, TenantID: input.TenantID, Topic: input.Topic, ObjectID: input.ObjectID, Status: outbox.StatusPending, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return outbox.OutboxJob{}, err
	}
	return value.Clone(), nil
}
func (service *OutboxJobService) Advance(ctx context.Context, tenant, id string, next outbox.Status, expected int64) (outbox.OutboxJob, error) {
	select {
	case <-ctx.Done():
		return outbox.OutboxJob{}, fault.Wrap(fault.CodeCanceled, "outbox.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *OutboxJobService) Get(ctx context.Context, tenant, id string) (outbox.OutboxJob, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return outbox.OutboxJob{}, fault.New(fault.CodeInvalid, "outbox.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
