package usecase

import (
	"context"
	"modelevidenceops/internal/domain/casefile"
	"modelevidenceops/internal/repository"
	"modelevidenceops/internal/store"
	"path/filepath"
	"testing"
	"time"
)

func TestCaseUsecaseCreateAdvanceCancel(t *testing.T) {
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "usecase.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo, err := repository.NewCaseFileRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 19, 3, 0, 0, 0, time.UTC)
	service := NewCaseFileService(repo, func() time.Time { return now })
	value, err := service.Create(context.Background(), CreateCaseFileInput{ID: "case-1", TenantID: "tenant-a", CaseNumber: "BJ-001", Jurisdiction: "Beijing", Labels: map[string]string{"kind": "criminal"}})
	if err != nil || value.Status != casefile.StatusReceived {
		t.Fatal(value, err)
	}
	now = now.Add(time.Minute)
	advanced, err := service.Advance(context.Background(), "tenant-a", "case-1", casefile.StatusSealed, 1)
	if err != nil || advanced.Version != 2 {
		t.Fatal(advanced, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = service.Advance(ctx, "tenant-a", "case-1", casefile.StatusHeld, 2); err == nil {
		t.Fatal("canceled context should fail")
	}
	loaded, err := service.Get(context.Background(), "tenant-a", "case-1")
	if err != nil || loaded.Status != casefile.StatusSealed {
		t.Fatal(loaded, err)
	}
}
