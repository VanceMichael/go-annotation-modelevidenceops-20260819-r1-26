package retention

import (
	"fmt"
	"modelevidenceops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusDraft      Status = "draft"
	StatusActive     Status = "active"
	StatusSuperseded Status = "superseded"
	StatusRetired    Status = "retired"
)

type RetentionPolicy struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	Jurisdiction string            `json:"jurisdiction"`
	PolicyCode   string            `json:"policy_code"`
	Status       Status            `json:"status"`
	Version      int64             `json:"version"`
	Labels       map[string]string `json:"labels"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

func (value RetentionPolicy) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fault.New(fault.CodeInvalid, "retention.validate", "id is required")
	}
	if strings.TrimSpace(value.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "retention.validate", "tenant is required")
	}
	if strings.TrimSpace(value.Jurisdiction) == "" {
		return fault.New(fault.CodeInvalid, "retention.validate", "Jurisdiction is required")
	}
	if strings.TrimSpace(value.PolicyCode) == "" {
		return fault.New(fault.CodeInvalid, "retention.validate", "PolicyCode is required")
	}
	if !value.Status.Valid() {
		return fault.New(fault.CodeInvalid, "retention.validate", "status is invalid")
	}
	if value.Version < 1 {
		return fault.New(fault.CodeInvalid, "retention.validate", "version must be positive")
	}
	if value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "retention.validate", "timestamps are required")
	}
	if value.UpdatedAt.Before(value.CreatedAt) {
		return fault.New(fault.CodeInvalid, "retention.validate", "updated time precedes creation")
	}
	for key, value := range value.Labels {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "retention.validate", "labels must have non-empty keys and values")
		}
	}
	return nil
}

func (status Status) Valid() bool {
	switch status {
	case StatusDraft, StatusActive, StatusSuperseded, StatusRetired:
		return true
	default:
		return false
	}
}

func (value RetentionPolicy) String() string {
	return fmt.Sprintf("%s/%s@%d", value.TenantID, value.ID, value.Version)
}
