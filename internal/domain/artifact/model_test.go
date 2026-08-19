package artifact

import (
	"testing"
	"time"
)

func validValue(now time.Time) ModelArtifact {
	return ModelArtifact{ID: "item-1", TenantID: "tenant-a", Digest: "a-1", MediaType: "b-1", Status: StatusReceived, Version: 1, Labels: map[string]string{"source": "court"}, CreatedAt: now, UpdatedAt: now}
}

func TestModelArtifactLifecycle(t *testing.T) {
	now := time.Date(2026, 8, 19, 3, 0, 0, 0, time.UTC)
	value := validValue(now)
	if err := value.Validate(); err != nil {
		t.Fatal(err)
	}
	next, err := value.Transition(StatusHashed, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if next.Status != StatusHashed || next.Version != 2 {
		t.Fatalf("unexpected transition: %+v", next)
	}
	if err := next.CheckVersion(2); err != nil {
		t.Fatal(err)
	}
	if _, err := next.Transition(StatusReceived, now.Add(2*time.Minute)); err == nil {
		t.Fatal("expected reverse transition rejection")
	}
}

func TestModelArtifactValidationAndIsolation(t *testing.T) {
	now := time.Date(2026, 8, 19, 3, 0, 0, 0, time.UTC)
	value := validValue(now)
	broken := value
	broken.ID = ""
	if err := broken.Validate(); err == nil {
		t.Fatal("missing ID should fail")
	}
	clone := value.Clone()
	clone.Labels["source"] = "changed"
	if value.Labels["source"] != "court" {
		t.Fatal("clone polluted original labels")
	}
	all := CloneAll([]ModelArtifact{value})
	all[0].Labels["source"] = "batch-change"
	if value.Labels["source"] != "court" {
		t.Fatal("batch clone polluted original")
	}
	indexed := IndexByID([]ModelArtifact{value})
	item := indexed[value.ID]
	item.Labels["source"] = "map-change"
	if value.Labels["source"] != "court" {
		t.Fatal("index polluted original")
	}
}

func TestModelArtifactInvalidTimesAndVersions(t *testing.T) {
	now := time.Date(2026, 8, 19, 3, 0, 0, 0, time.UTC)
	value := validValue(now)
	if _, err := value.Transition(StatusHashed, now.Add(-time.Second)); err == nil {
		t.Fatal("past transition time should fail")
	}
	if err := value.CheckVersion(2); err == nil {
		t.Fatal("stale version should conflict")
	}
	invalid := value
	invalid.Labels = map[string]string{"": "bad"}
	if err := invalid.Validate(); err == nil {
		t.Fatal("empty label key should fail")
	}
}
