package artifact

import (
	"fmt"
	"modelevidenceops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusReceived    Status = "received"
	StatusHashed      Status = "hashed"
	StatusSealed      Status = "sealed"
	StatusQuarantined Status = "quarantined"
	StatusReleased    Status = "released"
)

type ModelArtifact struct {
	ID        string            `json:"id"`
	TenantID  string            `json:"tenant_id"`
	Digest    string            `json:"digest"`
	MediaType string            `json:"media_type"`
	Status    Status            `json:"status"`
	Version   int64             `json:"version"`
	Labels    map[string]string `json:"labels"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func (value ModelArtifact) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fault.New(fault.CodeInvalid, "artifact.validate", "id is required")
	}
	if strings.TrimSpace(value.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "artifact.validate", "tenant is required")
	}
	if strings.TrimSpace(value.Digest) == "" {
		return fault.New(fault.CodeInvalid, "artifact.validate", "Digest is required")
	}
	if strings.TrimSpace(value.MediaType) == "" {
		return fault.New(fault.CodeInvalid, "artifact.validate", "MediaType is required")
	}
	if !value.Status.Valid() {
		return fault.New(fault.CodeInvalid, "artifact.validate", "status is invalid")
	}
	if value.Version < 1 {
		return fault.New(fault.CodeInvalid, "artifact.validate", "version must be positive")
	}
	if value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "artifact.validate", "timestamps are required")
	}
	if value.UpdatedAt.Before(value.CreatedAt) {
		return fault.New(fault.CodeInvalid, "artifact.validate", "updated time precedes creation")
	}
	for key, value := range value.Labels {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "artifact.validate", "labels must have non-empty keys and values")
		}
	}
	return nil
}

func (status Status) Valid() bool {
	switch status {
	case StatusReceived, StatusHashed, StatusSealed, StatusQuarantined, StatusReleased:
		return true
	default:
		return false
	}
}

func (value ModelArtifact) String() string {
	return fmt.Sprintf("%s/%s@%d", value.TenantID, value.ID, value.Version)
}
