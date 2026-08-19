package usecase

import (
	"context"
	"modelevidenceops/internal/domain/courtrequest"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type CourtRequestService struct {
	repository *repository.CourtRequestRepository
	now        func() time.Time
}

func NewCourtRequestService(repository *repository.CourtRequestRepository, now func() time.Time) *CourtRequestService {
	if now == nil {
		now = time.Now
	}
	return &CourtRequestService{repository: repository, now: now}
}

type CreateCourtRequestInput struct {
	ID, TenantID, CaseID, CourtName string
	Labels                          map[string]string
}

func (service *CourtRequestService) Create(ctx context.Context, input CreateCourtRequestInput) (courtrequest.CourtRequest, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return courtrequest.CourtRequest{}, fault.New(fault.CodeInvalid, "courtrequest.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := courtrequest.CourtRequest{ID: input.ID, TenantID: input.TenantID, CaseID: input.CaseID, CourtName: input.CourtName, Status: courtrequest.StatusReceived, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return courtrequest.CourtRequest{}, err
	}
	return value.Clone(), nil
}
func (service *CourtRequestService) Advance(ctx context.Context, tenant, id string, next courtrequest.Status, expected int64) (courtrequest.CourtRequest, error) {
	select {
	case <-ctx.Done():
		return courtrequest.CourtRequest{}, fault.Wrap(fault.CodeCanceled, "courtrequest.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *CourtRequestService) Get(ctx context.Context, tenant, id string) (courtrequest.CourtRequest, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return courtrequest.CourtRequest{}, fault.New(fault.CodeInvalid, "courtrequest.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
