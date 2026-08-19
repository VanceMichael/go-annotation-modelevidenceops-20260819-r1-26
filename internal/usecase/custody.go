package usecase

import (
	"context"
	"modelevidenceops/internal/domain/custody"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type CustodyTransferService struct {
	repository *repository.CustodyTransferRepository
	now        func() time.Time
}

func NewCustodyTransferService(repository *repository.CustodyTransferRepository, now func() time.Time) *CustodyTransferService {
	if now == nil {
		now = time.Now
	}
	return &CustodyTransferService{repository: repository, now: now}
}

type CreateCustodyTransferInput struct {
	ID, TenantID, ArtifactID, Recipient string
	Labels                              map[string]string
}

func (service *CustodyTransferService) Create(ctx context.Context, input CreateCustodyTransferInput) (custody.CustodyTransfer, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return custody.CustodyTransfer{}, fault.New(fault.CodeInvalid, "custody.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := custody.CustodyTransfer{ID: input.ID, TenantID: input.TenantID, ArtifactID: input.ArtifactID, Recipient: input.Recipient, Status: custody.StatusPrepared, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return custody.CustodyTransfer{}, err
	}
	return value.Clone(), nil
}
func (service *CustodyTransferService) Advance(ctx context.Context, tenant, id string, next custody.Status, expected int64) (custody.CustodyTransfer, error) {
	select {
	case <-ctx.Done():
		return custody.CustodyTransfer{}, fault.Wrap(fault.CodeCanceled, "custody.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *CustodyTransferService) Get(ctx context.Context, tenant, id string) (custody.CustodyTransfer, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return custody.CustodyTransfer{}, fault.New(fault.CodeInvalid, "custody.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
