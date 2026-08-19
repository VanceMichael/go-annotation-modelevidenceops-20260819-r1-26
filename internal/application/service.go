package application

import (
	"context"
	"encoding/json"
	"modelevidenceops/internal/fault"
	"modelevidenceops/internal/policy"
	"modelevidenceops/internal/store"
	"time"
)

type Service struct {
	DB  *store.Database
	Now func() time.Time
}
type ReceiveArtifactInput struct {
	TenantID   string `json:"tenant_id"`
	CaseID     string `json:"case_id"`
	ArtifactID string `json:"artifact_id"`
	Digest     string `json:"digest"`
	ActorID    string `json:"actor_id"`
}
type ReceiveArtifactResult struct{ ArtifactID, CustodyHash string }

func (s *Service) ReceiveArtifact(ctx context.Context, input ReceiveArtifactInput) (ReceiveArtifactResult, error) {
	if input.TenantID == "" || input.CaseID == "" || input.ArtifactID == "" || input.Digest == "" || input.ActorID == "" {
		return ReceiveArtifactResult{}, fault.New(fault.CodeInvalid, "artifact.receive", "input is incomplete")
	}
	repo, _ := store.NewRepository(s.DB, "artifacts")
	raw, _ := json.Marshal(map[string]string{"case_id": input.CaseID, "digest": input.Digest, "received_by": input.ActorID})
	record := store.Record{ID: input.ArtifactID, TenantID: input.TenantID, Status: "received", Version: 1, Data: raw}
	if err := repo.Create(ctx, record); err != nil {
		return ReceiveArtifactResult{}, err
	}
	hash, err := s.DB.AppendCustody(ctx, store.CustodyEvent{TenantID: input.TenantID, CaseID: input.CaseID, ArtifactID: input.ArtifactID, ActorID: input.ActorID, OccurredAt: s.Now().UTC()})
	if err != nil {
		return ReceiveArtifactResult{}, err
	}
	return ReceiveArtifactResult{ArtifactID: input.ArtifactID, CustodyHash: hash}, nil
}

type ApproveFindingInput struct {
	TenantID   string `json:"tenant_id"`
	FindingID  string `json:"finding_id"`
	ReviewerID string `json:"reviewer_id"`
	Role       string `json:"role"`
}

func (s *Service) ApproveFinding(ctx context.Context, input ApproveFindingInput) (bool, error) {
	if err := s.DB.RecordReview(ctx, input.TenantID, input.FindingID, input.ReviewerID, input.Role, "approved"); err != nil {
		return false, err
	}
	count, err := s.DB.ReviewQuorum(ctx, input.TenantID, input.FindingID)
	if err != nil {
		return false, err
	}
	result, err := policy.EvaluateFindingNeedsIndependentReview(policy.Context{TenantID: input.TenantID, Approvals: count, RequiredApprovals: 2})
	if err != nil {
		return false, err
	}
	return result.Allowed, nil
}
