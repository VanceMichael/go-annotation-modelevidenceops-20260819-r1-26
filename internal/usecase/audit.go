package usecase

import (
	"context"
	"modelevidenceops/internal/domain/audit"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type AuditEventService struct {
	repository *repository.AuditEventRepository
	now        func() time.Time
}

func NewAuditEventService(repository *repository.AuditEventRepository, now func() time.Time) *AuditEventService {
	if now == nil {
		now = time.Now
	}
	return &AuditEventService{repository: repository, now: now}
}

type CreateAuditEventInput struct {
	ID, TenantID, ActorID, Action string
	Labels                        map[string]string
}

func (service *AuditEventService) Create(ctx context.Context, input CreateAuditEventInput) (audit.AuditEvent, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return audit.AuditEvent{}, fault.New(fault.CodeInvalid, "audit.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := audit.AuditEvent{ID: input.ID, TenantID: input.TenantID, ActorID: input.ActorID, Action: input.Action, Status: audit.StatusRecorded, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return audit.AuditEvent{}, err
	}
	return value.Clone(), nil
}
func (service *AuditEventService) Advance(ctx context.Context, tenant, id string, next audit.Status, expected int64) (audit.AuditEvent, error) {
	select {
	case <-ctx.Done():
		return audit.AuditEvent{}, fault.Wrap(fault.CodeCanceled, "audit.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *AuditEventService) Get(ctx context.Context, tenant, id string) (audit.AuditEvent, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return audit.AuditEvent{}, fault.New(fault.CodeInvalid, "audit.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
