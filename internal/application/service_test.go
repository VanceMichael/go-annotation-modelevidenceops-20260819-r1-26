package application

import (
	"context"
	"modelevidenceops/internal/store"
	"path/filepath"
	"testing"
	"time"
)

func newService(t *testing.T) *Service {
	t.Helper()
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "service.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return &Service{DB: db, Now: func() time.Time { return time.Date(2026, 8, 19, 3, 0, 0, 0, time.UTC) }}
}
func TestReceiveArtifactAndReviewQuorum(t *testing.T) {
	service := newService(t)
	result, err := service.ReceiveArtifact(context.Background(), ReceiveArtifactInput{TenantID: "tenant-a", CaseID: "case-1", ArtifactID: "artifact-1", Digest: "abc", ActorID: "officer-1"})
	if err != nil || result.CustodyHash == "" {
		t.Fatal(result, err)
	}
	approved, err := service.ApproveFinding(context.Background(), ApproveFindingInput{TenantID: "tenant-a", FindingID: "finding-1", ReviewerID: "examiner-2", Role: "technical"})
	if err != nil || approved {
		t.Fatalf("first review: approved=%v err=%v", approved, err)
	}
	approved, err = service.ApproveFinding(context.Background(), ApproveFindingInput{TenantID: "tenant-a", FindingID: "finding-1", ReviewerID: "counsel-1", Role: "legal"})
	if err != nil || !approved {
		t.Fatalf("quorum: approved=%v err=%v", approved, err)
	}
}
