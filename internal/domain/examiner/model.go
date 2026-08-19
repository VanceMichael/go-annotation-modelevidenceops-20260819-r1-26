package examiner

import (
	"fmt"
	"modelevidenceops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusActive    Status = "active"
	StatusSuspended Status = "suspended"
	StatusRetired   Status = "retired"
)

type Examiner struct {
	ID            string            `json:"id"`
	TenantID      string            `json:"tenant_id"`
	LicenseNumber string            `json:"license_number"`
	Organization  string            `json:"organization"`
	Status        Status            `json:"status"`
	Version       int64             `json:"version"`
	Labels        map[string]string `json:"labels"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

func (value Examiner) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fault.New(fault.CodeInvalid, "examiner.validate", "id is required")
	}
	if strings.TrimSpace(value.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "examiner.validate", "tenant is required")
	}
	if strings.TrimSpace(value.LicenseNumber) == "" {
		return fault.New(fault.CodeInvalid, "examiner.validate", "LicenseNumber is required")
	}
	if strings.TrimSpace(value.Organization) == "" {
		return fault.New(fault.CodeInvalid, "examiner.validate", "Organization is required")
	}
	if !value.Status.Valid() {
		return fault.New(fault.CodeInvalid, "examiner.validate", "status is invalid")
	}
	if value.Version < 1 {
		return fault.New(fault.CodeInvalid, "examiner.validate", "version must be positive")
	}
	if value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "examiner.validate", "timestamps are required")
	}
	if value.UpdatedAt.Before(value.CreatedAt) {
		return fault.New(fault.CodeInvalid, "examiner.validate", "updated time precedes creation")
	}
	for key, value := range value.Labels {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "examiner.validate", "labels must have non-empty keys and values")
		}
	}
	return nil
}

func (status Status) Valid() bool {
	switch status {
	case StatusPending, StatusActive, StatusSuspended, StatusRetired:
		return true
	default:
		return false
	}
}

func (value Examiner) String() string {
	return fmt.Sprintf("%s/%s@%d", value.TenantID, value.ID, value.Version)
}
