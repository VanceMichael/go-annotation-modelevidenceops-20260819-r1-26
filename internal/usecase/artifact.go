package usecase

import (
	"context"
	"modelevidenceops/internal/domain/artifact"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type ModelArtifactService struct {
	repository *repository.ModelArtifactRepository
	now        func() time.Time
}

func NewModelArtifactService(repository *repository.ModelArtifactRepository, now func() time.Time) *ModelArtifactService {
	if now == nil {
		now = time.Now
	}
	return &ModelArtifactService{repository: repository, now: now}
}

type CreateModelArtifactInput struct {
	ID, TenantID, Digest, MediaType string
	Labels                          map[string]string
}

func (service *ModelArtifactService) Create(ctx context.Context, input CreateModelArtifactInput) (artifact.ModelArtifact, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return artifact.ModelArtifact{}, fault.New(fault.CodeInvalid, "artifact.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := artifact.ModelArtifact{ID: input.ID, TenantID: input.TenantID, Digest: input.Digest, MediaType: input.MediaType, Status: artifact.StatusReceived, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return artifact.ModelArtifact{}, err
	}
	return value.Clone(), nil
}
func (service *ModelArtifactService) Advance(ctx context.Context, tenant, id string, next artifact.Status, expected int64) (artifact.ModelArtifact, error) {
	select {
	case <-ctx.Done():
		return artifact.ModelArtifact{}, fault.Wrap(fault.CodeCanceled, "artifact.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *ModelArtifactService) Get(ctx context.Context, tenant, id string) (artifact.ModelArtifact, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return artifact.ModelArtifact{}, fault.New(fault.CodeInvalid, "artifact.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
func cloneLabels(input map[string]string) map[string]string {
	if input == nil {
		return map[string]string{}
	}
	result := make(map[string]string, len(input))
	for key, value := range input {
		result[key] = value
	}
	return result
}
