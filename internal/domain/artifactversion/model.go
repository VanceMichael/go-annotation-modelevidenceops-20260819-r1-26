package artifactversion

import (
	"fmt"
	"modelevidenceops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusRegistered Status = "registered"
	StatusVerified   Status = "verified"
	StatusSuperseded Status = "superseded"
	StatusFrozen     Status = "frozen"
)

type ArtifactVersion struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	ArtifactID   string            `json:"artifact_i_d"`
	VersionLabel string            `json:"version_label"`
	Status       Status            `json:"status"`
	Version      int64             `json:"version"`
	Labels       map[string]string `json:"labels"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

func (value ArtifactVersion) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fault.New(fault.CodeInvalid, "artifactversion.validate", "id is required")
	}
	if strings.TrimSpace(value.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "artifactversion.validate", "tenant is required")
	}
	if strings.TrimSpace(value.ArtifactID) == "" {
		return fault.New(fault.CodeInvalid, "artifactversion.validate", "ArtifactID is required")
	}
	if strings.TrimSpace(value.VersionLabel) == "" {
		return fault.New(fault.CodeInvalid, "artifactversion.validate", "VersionLabel is required")
	}
	if !value.Status.Valid() {
		return fault.New(fault.CodeInvalid, "artifactversion.validate", "status is invalid")
	}
	if value.Version < 1 {
		return fault.New(fault.CodeInvalid, "artifactversion.validate", "version must be positive")
	}
	if value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "artifactversion.validate", "timestamps are required")
	}
	if value.UpdatedAt.Before(value.CreatedAt) {
		return fault.New(fault.CodeInvalid, "artifactversion.validate", "updated time precedes creation")
	}
	for key, value := range value.Labels {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "artifactversion.validate", "labels must have non-empty keys and values")
		}
	}
	return nil
}

func (status Status) Valid() bool {
	switch status {
	case StatusRegistered, StatusVerified, StatusSuperseded, StatusFrozen:
		return true
	default:
		return false
	}
}

func (value ArtifactVersion) String() string {
	return fmt.Sprintf("%s/%s@%d", value.TenantID, value.ID, value.Version)
}
