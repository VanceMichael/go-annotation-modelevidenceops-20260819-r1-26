package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"modelevidenceops/internal/application"
	"modelevidenceops/internal/store"
)

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	database, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "http.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	service := &application.Service{
		DB: database,
		Now: func() time.Time {
			return time.Date(2026, 8, 19, 3, 0, 0, 0, time.UTC)
		},
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	server := httptest.NewServer(New(service, logger).Handler())
	t.Cleanup(server.Close)
	return server
}

func request(t *testing.T, method, url string, body any) (*http.Response, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Tenant-ID", "tenant-a")
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	result := map[string]any{}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	return response, result
}

func TestHealthAndReadiness(t *testing.T) {
	server := testServer(t)
	for _, path := range []string{"/healthz", "/readyz"} {
		response, result := request(t, http.MethodGet, server.URL+path, nil)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("%s status=%d result=%v", path, response.StatusCode, result)
		}
		if result["status"] == "" {
			t.Fatalf("%s omitted status: %v", path, result)
		}
		if response.Header.Get("X-Request-ID") == "" {
			t.Fatalf("%s omitted request ID", path)
		}
	}
}

func TestReceiveArtifactContract(t *testing.T) {
	server := testServer(t)
	input := map[string]string{
		"case_id":     "case-1",
		"artifact_id": "artifact-1",
		"digest":      "sha256:abc",
		"actor_id":    "officer-1",
	}
	response, result := request(t, http.MethodPost, server.URL+"/api/artifacts/receive", input)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("status=%d result=%v", response.StatusCode, result)
	}
	if result["ArtifactID"] != "artifact-1" && result["artifact_id"] != "artifact-1" {
		t.Fatalf("unexpected artifact response: %v", result)
	}
	if result["CustodyHash"] == "" && result["custody_hash"] == "" {
		t.Fatalf("custody hash missing: %v", result)
	}

	duplicate, duplicateResult := request(t, http.MethodPost, server.URL+"/api/artifacts/receive", input)
	if duplicate.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate status=%d result=%v", duplicate.StatusCode, duplicateResult)
	}
}

func TestReceiveArtifactValidation(t *testing.T) {
	server := testServer(t)
	cases := []map[string]string{
		{"case_id": "case-1", "artifact_id": "artifact-1", "digest": "sha256:abc"},
		{"artifact_id": "artifact-1", "digest": "sha256:abc", "actor_id": "officer-1"},
		{"case_id": "case-1", "digest": "sha256:abc", "actor_id": "officer-1"},
		{"case_id": "case-1", "artifact_id": "artifact-1", "actor_id": "officer-1"},
	}
	for index, input := range cases {
		response, result := request(t, http.MethodPost, server.URL+"/api/artifacts/receive", input)
		if response.StatusCode != http.StatusBadRequest {
			t.Fatalf("case %d status=%d result=%v", index, response.StatusCode, result)
		}
		if result["error"] == nil {
			t.Fatalf("case %d omitted error: %v", index, result)
		}
	}
}

func TestFindingReviewQuorumContract(t *testing.T) {
	server := testServer(t)
	first := map[string]string{"reviewer_id": "examiner-2", "role": "technical"}
	response, result := request(t, http.MethodPost, server.URL+"/api/findings/finding-1/reviews", first)
	if response.StatusCode != http.StatusOK || result["quorum_met"] != false {
		t.Fatalf("first review status=%d result=%v", response.StatusCode, result)
	}
	second := map[string]string{"reviewer_id": "counsel-1", "role": "legal"}
	response, result = request(t, http.MethodPost, server.URL+"/api/findings/finding-1/reviews", second)
	if response.StatusCode != http.StatusOK || result["quorum_met"] != true {
		t.Fatalf("second review status=%d result=%v", response.StatusCode, result)
	}
	response, result = request(t, http.MethodPost, server.URL+"/api/findings/finding-1/reviews", second)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate review status=%d result=%v", response.StatusCode, result)
	}
}
