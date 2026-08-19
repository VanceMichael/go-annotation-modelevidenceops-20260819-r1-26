package custody

import (
	"fmt"
	"modelevidenceops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusPrepared Status = "prepared"
	StatusAccepted Status = "accepted"
	StatusRejected Status = "rejected"
	StatusReturned Status = "returned"
)

type CustodyTransfer struct {
	ID         string            `json:"id"`
	TenantID   string            `json:"tenant_id"`
	ArtifactID string            `json:"artifact_i_d"`
	Recipient  string            `json:"recipient"`
	Status     Status            `json:"status"`
	Version    int64             `json:"version"`
	Labels     map[string]string `json:"labels"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

func (value CustodyTransfer) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fault.New(fault.CodeInvalid, "custody.validate", "id is required")
	}
	if strings.TrimSpace(value.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "custody.validate", "tenant is required")
	}
	if strings.TrimSpace(value.ArtifactID) == "" {
		return fault.New(fault.CodeInvalid, "custody.validate", "ArtifactID is required")
	}
	if strings.TrimSpace(value.Recipient) == "" {
		return fault.New(fault.CodeInvalid, "custody.validate", "Recipient is required")
	}
	if !value.Status.Valid() {
		return fault.New(fault.CodeInvalid, "custody.validate", "status is invalid")
	}
	if value.Version < 1 {
		return fault.New(fault.CodeInvalid, "custody.validate", "version must be positive")
	}
	if value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "custody.validate", "timestamps are required")
	}
	if value.UpdatedAt.Before(value.CreatedAt) {
		return fault.New(fault.CodeInvalid, "custody.validate", "updated time precedes creation")
	}
	for key, value := range value.Labels {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "custody.validate", "labels must have non-empty keys and values")
		}
	}
	return nil
}

func (status Status) Valid() bool {
	switch status {
	case StatusPrepared, StatusAccepted, StatusRejected, StatusReturned:
		return true
	default:
		return false
	}
}

func (value CustodyTransfer) String() string {
	return fmt.Sprintf("%s/%s@%d", value.TenantID, value.ID, value.Version)
}
