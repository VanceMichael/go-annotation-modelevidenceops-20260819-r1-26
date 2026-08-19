package usecase

import (
	"context"
	"modelevidenceops/internal/domain/seal"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type EvidenceSealService struct {
	repository *repository.EvidenceSealRepository
	now        func() time.Time
}

func NewEvidenceSealService(repository *repository.EvidenceSealRepository, now func() time.Time) *EvidenceSealService {
	if now == nil {
		now = time.Now
	}
	return &EvidenceSealService{repository: repository, now: now}
}

type CreateEvidenceSealInput struct {
	ID, TenantID, ArtifactID, SealCode string
	Labels                             map[string]string
}

func (service *EvidenceSealService) Create(ctx context.Context, input CreateEvidenceSealInput) (seal.EvidenceSeal, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return seal.EvidenceSeal{}, fault.New(fault.CodeInvalid, "seal.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := seal.EvidenceSeal{ID: input.ID, TenantID: input.TenantID, ArtifactID: input.ArtifactID, SealCode: input.SealCode, Status: seal.StatusDraft, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return seal.EvidenceSeal{}, err
	}
	return value.Clone(), nil
}
func (service *EvidenceSealService) Advance(ctx context.Context, tenant, id string, next seal.Status, expected int64) (seal.EvidenceSeal, error) {
	select {
	case <-ctx.Done():
		return seal.EvidenceSeal{}, fault.Wrap(fault.CodeCanceled, "seal.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *EvidenceSealService) Get(ctx context.Context, tenant, id string) (seal.EvidenceSeal, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return seal.EvidenceSeal{}, fault.New(fault.CodeInvalid, "seal.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
