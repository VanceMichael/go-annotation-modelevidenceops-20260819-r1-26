package finding

import (
	"fmt"
	"modelevidenceops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusDraft     Status = "draft"
	StatusSubmitted Status = "submitted"
	StatusReviewed  Status = "reviewed"
	StatusSigned    Status = "signed"
	StatusWithdrawn Status = "withdrawn"
)

type Finding struct {
	ID          string            `json:"id"`
	TenantID    string            `json:"tenant_id"`
	JobID       string            `json:"job_i_d"`
	FindingType string            `json:"finding_type"`
	Status      Status            `json:"status"`
	Version     int64             `json:"version"`
	Labels      map[string]string `json:"labels"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func (value Finding) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fault.New(fault.CodeInvalid, "finding.validate", "id is required")
	}
	if strings.TrimSpace(value.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "finding.validate", "tenant is required")
	}
	if strings.TrimSpace(value.JobID) == "" {
		return fault.New(fault.CodeInvalid, "finding.validate", "JobID is required")
	}
	if strings.TrimSpace(value.FindingType) == "" {
		return fault.New(fault.CodeInvalid, "finding.validate", "FindingType is required")
	}
	if !value.Status.Valid() {
		return fault.New(fault.CodeInvalid, "finding.validate", "status is invalid")
	}
	if value.Version < 1 {
		return fault.New(fault.CodeInvalid, "finding.validate", "version must be positive")
	}
	if value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "finding.validate", "timestamps are required")
	}
	if value.UpdatedAt.Before(value.CreatedAt) {
		return fault.New(fault.CodeInvalid, "finding.validate", "updated time precedes creation")
	}
	for key, value := range value.Labels {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "finding.validate", "labels must have non-empty keys and values")
		}
	}
	return nil
}

func (status Status) Valid() bool {
	switch status {
	case StatusDraft, StatusSubmitted, StatusReviewed, StatusSigned, StatusWithdrawn:
		return true
	default:
		return false
	}
}

func (value Finding) String() string {
	return fmt.Sprintf("%s/%s@%d", value.TenantID, value.ID, value.Version)
}
