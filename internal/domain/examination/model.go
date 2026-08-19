package examination

import (
	"fmt"
	"modelevidenceops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusQueued   Status = "queued"
	StatusAssigned Status = "assigned"
	StatusRunning  Status = "running"
	StatusReview   Status = "review"
	StatusSigned   Status = "signed"
	StatusFailed   Status = "failed"
)

type ExaminationJob struct {
	ID         string            `json:"id"`
	TenantID   string            `json:"tenant_id"`
	CaseID     string            `json:"case_i_d"`
	ArtifactID string            `json:"artifact_i_d"`
	Status     Status            `json:"status"`
	Version    int64             `json:"version"`
	Labels     map[string]string `json:"labels"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

func (value ExaminationJob) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fault.New(fault.CodeInvalid, "examination.validate", "id is required")
	}
	if strings.TrimSpace(value.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "examination.validate", "tenant is required")
	}
	if strings.TrimSpace(value.CaseID) == "" {
		return fault.New(fault.CodeInvalid, "examination.validate", "CaseID is required")
	}
	if strings.TrimSpace(value.ArtifactID) == "" {
		return fault.New(fault.CodeInvalid, "examination.validate", "ArtifactID is required")
	}
	if !value.Status.Valid() {
		return fault.New(fault.CodeInvalid, "examination.validate", "status is invalid")
	}
	if value.Version < 1 {
		return fault.New(fault.CodeInvalid, "examination.validate", "version must be positive")
	}
	if value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "examination.validate", "timestamps are required")
	}
	if value.UpdatedAt.Before(value.CreatedAt) {
		return fault.New(fault.CodeInvalid, "examination.validate", "updated time precedes creation")
	}
	for key, value := range value.Labels {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "examination.validate", "labels must have non-empty keys and values")
		}
	}
	return nil
}

func (status Status) Valid() bool {
	switch status {
	case StatusQueued, StatusAssigned, StatusRunning, StatusReview, StatusSigned, StatusFailed:
		return true
	default:
		return false
	}
}

func (value ExaminationJob) String() string {
	return fmt.Sprintf("%s/%s@%d", value.TenantID, value.ID, value.Version)
}
