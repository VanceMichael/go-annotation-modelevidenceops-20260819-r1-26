package usecase

import (
	"context"
	"modelevidenceops/internal/domain/review"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/repository"
	"strings"
	"time"
)

type ReviewSignatureService struct {
	repository *repository.ReviewSignatureRepository
	now        func() time.Time
}

func NewReviewSignatureService(repository *repository.ReviewSignatureRepository, now func() time.Time) *ReviewSignatureService {
	if now == nil {
		now = time.Now
	}
	return &ReviewSignatureService{repository: repository, now: now}
}

type CreateReviewSignatureInput struct {
	ID, TenantID, ObjectID, ReviewerID string
	Labels                             map[string]string
}

func (service *ReviewSignatureService) Create(ctx context.Context, input CreateReviewSignatureInput) (review.ReviewSignature, error) {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.TenantID) == "" {
		return review.ReviewSignature{}, fault.New(fault.CodeInvalid, "review.usecase.create", "identity is required")
	}
	now := service.now().UTC()
	value := review.ReviewSignature{ID: input.ID, TenantID: input.TenantID, ObjectID: input.ObjectID, ReviewerID: input.ReviewerID, Status: review.StatusRequested, Version: 1, Labels: cloneLabels(input.Labels), CreatedAt: now, UpdatedAt: now}
	if err := service.repository.Create(ctx, value); err != nil {
		return review.ReviewSignature{}, err
	}
	return value.Clone(), nil
}
func (service *ReviewSignatureService) Advance(ctx context.Context, tenant, id string, next review.Status, expected int64) (review.ReviewSignature, error) {
	select {
	case <-ctx.Done():
		return review.ReviewSignature{}, fault.Wrap(fault.CodeCanceled, "review.usecase.advance", "request canceled", ctx.Err())
	default:
	}
	return service.repository.Transition(ctx, tenant, id, next, expected, service.now().UTC())
}
func (service *ReviewSignatureService) Get(ctx context.Context, tenant, id string) (review.ReviewSignature, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(id) == "" {
		return review.ReviewSignature{}, fault.New(fault.CodeInvalid, "review.usecase.get", "tenant and ID are required")
	}
	return service.repository.Get(ctx, tenant, id)
}
