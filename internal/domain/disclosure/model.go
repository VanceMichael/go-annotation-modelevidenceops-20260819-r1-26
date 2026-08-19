package disclosure

import (
	"fmt"
	"modelevidenceops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusDraft    Status = "draft"
	StatusReview   Status = "review"
	StatusApproved Status = "approved"
	StatusReleased Status = "released"
	StatusRecalled Status = "recalled"
)

type DisclosurePackage struct {
	ID             string            `json:"id"`
	TenantID       string            `json:"tenant_id"`
	CaseID         string            `json:"case_i_d"`
	CourtRequestID string            `json:"court_request_i_d"`
	Status         Status            `json:"status"`
	Version        int64             `json:"version"`
	Labels         map[string]string `json:"labels"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

func (value DisclosurePackage) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fault.New(fault.CodeInvalid, "disclosure.validate", "id is required")
	}
	if strings.TrimSpace(value.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "disclosure.validate", "tenant is required")
	}
	if strings.TrimSpace(value.CaseID) == "" {
		return fault.New(fault.CodeInvalid, "disclosure.validate", "CaseID is required")
	}
	if strings.TrimSpace(value.CourtRequestID) == "" {
		return fault.New(fault.CodeInvalid, "disclosure.validate", "CourtRequestID is required")
	}
	if !value.Status.Valid() {
		return fault.New(fault.CodeInvalid, "disclosure.validate", "status is invalid")
	}
	if value.Version < 1 {
		return fault.New(fault.CodeInvalid, "disclosure.validate", "version must be positive")
	}
	if value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "disclosure.validate", "timestamps are required")
	}
	if value.UpdatedAt.Before(value.CreatedAt) {
		return fault.New(fault.CodeInvalid, "disclosure.validate", "updated time precedes creation")
	}
	for key, value := range value.Labels {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "disclosure.validate", "labels must have non-empty keys and values")
		}
	}
	return nil
}

func (status Status) Valid() bool {
	switch status {
	case StatusDraft, StatusReview, StatusApproved, StatusReleased, StatusRecalled:
		return true
	default:
		return false
	}
}

func (value DisclosurePackage) String() string {
	return fmt.Sprintf("%s/%s@%d", value.TenantID, value.ID, value.Version)
}
