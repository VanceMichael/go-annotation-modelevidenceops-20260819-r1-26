package store

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"
)

func openTest(t *testing.T) *Database {
	t.Helper()
	db, err := Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
func TestMigrationsRepositoriesAndRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "restart.db")
	db, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	repo, err := NewRepository(db, "cases")
	if err != nil {
		t.Fatal(err)
	}
	record := Record{ID: "case-1", TenantID: "tenant-a", Status: "received", Version: 1, Data: json.RawMessage(`{"case_number":"BJ-001"}`)}
	if err = repo.Create(context.Background(), record); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo, _ = NewRepository(db, "cases")
	loaded, err := repo.Get(context.Background(), "tenant-a", "case-1")
	if err != nil || loaded.Version != 1 {
		t.Fatalf("restart lost data: %+v %v", loaded, err)
	}
}
func TestOptimisticUpdateAndCustodyChain(t *testing.T) {
	db := openTest(t)
	repo, _ := NewRepository(db, "artifacts")
	record := Record{ID: "artifact-1", TenantID: "tenant-a", Status: "received", Version: 1, Data: json.RawMessage(`{"digest":"abc"}`)}
	if err := repo.Create(context.Background(), record); err != nil {
		t.Fatal(err)
	}
	record.Version = 2
	record.Status = "hashed"
	if err := repo.Update(context.Background(), record, 1); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(context.Background(), record, 1); err == nil {
		t.Fatal("stale update should fail")
	}
	event := CustodyEvent{TenantID: "tenant-a", CaseID: "case-1", ArtifactID: "artifact-1", ActorID: "examiner-1", OccurredAt: time.Now().UTC()}
	hash, err := db.AppendCustody(context.Background(), event)
	if err != nil || hash == "" {
		t.Fatal(hash, err)
	}
	event.PreviousHash = "wrong"
	event.OccurredAt = event.OccurredAt.Add(time.Minute)
	if _, err = db.AppendCustody(context.Background(), event); err == nil {
		t.Fatal("broken custody predecessor should fail")
	}
}
func TestReviewQuorum(t *testing.T) {
	db := openTest(t)
	ctx := context.Background()
	if err := db.RecordReview(ctx, "tenant-a", "finding-1", "reviewer-1", "technical", "approved"); err != nil {
		t.Fatal(err)
	}
	if err := db.RecordReview(ctx, "tenant-a", "finding-1", "reviewer-2", "legal", "approved"); err != nil {
		t.Fatal(err)
	}
	count, err := db.ReviewQuorum(ctx, "tenant-a", "finding-1")
	if err != nil || count != 2 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	if err := db.RecordReview(ctx, "tenant-a", "finding-1", "reviewer-2", "legal", "approved"); err == nil {
		t.Fatal("duplicate review should fail")
	}
}
