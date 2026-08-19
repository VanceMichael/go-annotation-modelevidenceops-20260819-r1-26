package usecase

import (
	"context"
	"modelevidenceops/internal/domain/artifactversion"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type ArtifactVersionService struct {
	repository *repository.ArtifactVersionRepository
	now        func() time.Time
}

func NewArtifactVersionService(repository *repository.ArtifactVersionRepository, now func() time.Time) *ArtifactVersionService {
	if now == nil {
		now = time.Now
	}
	return &ArtifactVersionService{repository: repository, now: now}
}

type CreateArtifactVersionInput struct {
	ID, TenantID, ArtifactID, VersionLabel string
	Labels                                 map[string]string
}

func (service *ArtifactVersionService) Create(ctx context.Context, input CreateArtifactVersionInput) (artifactversion.ArtifactVersion, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return artifactversion.ArtifactVersion{}, fault.New(fault.CodeInvalid, "artifactversion.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := artifactversion.ArtifactVersion{ID: input.ID, TenantID: input.TenantID, ArtifactID: input.ArtifactID, VersionLabel: input.VersionLabel, Status: artifactversion.StatusRegistered, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return artifactversion.ArtifactVersion{}, err
	}
	return value.Clone(), nil
}
func (service *ArtifactVersionService) Advance(ctx context.Context, tenant, id string, next artifactversion.Status, expected int64) (artifactversion.ArtifactVersion, error) {
	select {
	case <-ctx.Done():
		return artifactversion.ArtifactVersion{}, fault.Wrap(fault.CodeCanceled, "artifactversion.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *ArtifactVersionService) Get(ctx context.Context, tenant, id string) (artifactversion.ArtifactVersion, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return artifactversion.ArtifactVersion{}, fault.New(fault.CodeInvalid, "artifactversion.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
