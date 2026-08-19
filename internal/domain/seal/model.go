package seal

import (
	"fmt"
	"modelevidenceops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusDraft    Status = "draft"
	StatusActive   Status = "active"
	StatusBroken   Status = "broken"
	StatusReplaced Status = "replaced"
)

type EvidenceSeal struct {
	ID         string            `json:"id"`
	TenantID   string            `json:"tenant_id"`
	ArtifactID string            `json:"artifact_i_d"`
	SealCode   string            `json:"seal_code"`
	Status     Status            `json:"status"`
	Version    int64             `json:"version"`
	Labels     map[string]string `json:"labels"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

func (value EvidenceSeal) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fault.New(fault.CodeInvalid, "seal.validate", "id is required")
	}
	if strings.TrimSpace(value.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "seal.validate", "tenant is required")
	}
	if strings.TrimSpace(value.ArtifactID) == "" {
		return fault.New(fault.CodeInvalid, "seal.validate", "ArtifactID is required")
	}
	if strings.TrimSpace(value.SealCode) == "" {
		return fault.New(fault.CodeInvalid, "seal.validate", "SealCode is required")
	}
	if !value.Status.Valid() {
		return fault.New(fault.CodeInvalid, "seal.validate", "status is invalid")
	}
	if value.Version < 1 {
		return fault.New(fault.CodeInvalid, "seal.validate", "version must be positive")
	}
	if value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "seal.validate", "timestamps are required")
	}
	if value.UpdatedAt.Before(value.CreatedAt) {
		return fault.New(fault.CodeInvalid, "seal.validate", "updated time precedes creation")
	}
	for key, value := range value.Labels {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "seal.validate", "labels must have non-empty keys and values")
		}
	}
	return nil
}

func (status Status) Valid() bool {
	switch status {
	case StatusDraft, StatusActive, StatusBroken, StatusReplaced:
		return true
	default:
		return false
	}
}

func (value EvidenceSeal) String() string {
	return fmt.Sprintf("%s/%s@%d", value.TenantID, value.ID, value.Version)
}
