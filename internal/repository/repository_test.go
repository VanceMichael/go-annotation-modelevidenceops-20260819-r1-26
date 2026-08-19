package repository

import (
	"context"
	"modelevidenceops/internal/domain/artifact"
	"modelevidenceops/internal/domain/casefile"
	"modelevidenceops/internal/store"
	"path/filepath"
	"testing"
	"time"
)

func database(t *testing.T) *store.Database {
	t.Helper()
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "repository.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
func TestCaseAndArtifactRepositories(t *testing.T) {
	db := database(t)
	now := time.Date(2026, 8, 19, 3, 0, 0, 0, time.UTC)
	cases, err := NewCaseFileRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	caseValue := casefile.CaseFile{ID: "case-1", TenantID: "tenant-a", CaseNumber: "BJ-001", Jurisdiction: "Beijing", Status: casefile.StatusReceived, Version: 1, Labels: map[string]string{"kind": "criminal"}, CreatedAt: now, UpdatedAt: now}
	if err = cases.Create(context.Background(), caseValue); err != nil {
		t.Fatal(err)
	}
	loaded, err := cases.Get(context.Background(), "tenant-a", "case-1")
	if err != nil || loaded.CaseNumber != "BJ-001" {
		t.Fatal(loaded, err)
	}
	changed, err := cases.Transition(context.Background(), "tenant-a", "case-1", casefile.StatusSealed, 1, now.Add(time.Minute))
	if err != nil || changed.Version != 2 {
		t.Fatal(changed, err)
	}
	if _, err = cases.Transition(context.Background(), "tenant-a", "case-1", casefile.StatusHeld, 1, now.Add(2*time.Minute)); err == nil {
		t.Fatal("stale transition should fail")
	}
	artifacts, _ := NewModelArtifactRepository(db)
	artifactValue := artifact.ModelArtifact{ID: "artifact-1", TenantID: "tenant-a", Digest: "abc", MediaType: "application/octet-stream", Status: artifact.StatusReceived, Version: 1, Labels: map[string]string{"case": "case-1"}, CreatedAt: now, UpdatedAt: now}
	if err = artifacts.Create(context.Background(), artifactValue); err != nil {
		t.Fatal(err)
	}
	artifactValue.Labels["case"] = "changed"
	stored, err := artifacts.Get(context.Background(), "tenant-a", "artifact-1")
	if err != nil || stored.Labels["case"] != "case-1" {
		t.Fatalf("repository isolation failed: %+v %v", stored, err)
	}
}
