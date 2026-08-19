package courtrequest

import (
	"fmt"
	"modelevidenceops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusReceived  Status = "received"
	StatusValidated Status = "validated"
	StatusFulfilled Status = "fulfilled"
	StatusRejected  Status = "rejected"
	StatusWithdrawn Status = "withdrawn"
)

type CourtRequest struct {
	ID        string            `json:"id"`
	TenantID  string            `json:"tenant_id"`
	CaseID    string            `json:"case_i_d"`
	CourtName string            `json:"court_name"`
	Status    Status            `json:"status"`
	Version   int64             `json:"version"`
	Labels    map[string]string `json:"labels"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func (value CourtRequest) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fault.New(fault.CodeInvalid, "courtrequest.validate", "id is required")
	}
	if strings.TrimSpace(value.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "courtrequest.validate", "tenant is required")
	}
	if strings.TrimSpace(value.CaseID) == "" {
		return fault.New(fault.CodeInvalid, "courtrequest.validate", "CaseID is required")
	}
	if strings.TrimSpace(value.CourtName) == "" {
		return fault.New(fault.CodeInvalid, "courtrequest.validate", "CourtName is required")
	}
	if !value.Status.Valid() {
		return fault.New(fault.CodeInvalid, "courtrequest.validate", "status is invalid")
	}
	if value.Version < 1 {
		return fault.New(fault.CodeInvalid, "courtrequest.validate", "version must be positive")
	}
	if value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "courtrequest.validate", "timestamps are required")
	}
	if value.UpdatedAt.Before(value.CreatedAt) {
		return fault.New(fault.CodeInvalid, "courtrequest.validate", "updated time precedes creation")
	}
	for key, value := range value.Labels {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "courtrequest.validate", "labels must have non-empty keys and values")
		}
	}
	return nil
}

func (status Status) Valid() bool {
	switch status {
	case StatusReceived, StatusValidated, StatusFulfilled, StatusRejected, StatusWithdrawn:
		return true
	default:
		return false
	}
}

func (value CourtRequest) String() string {
	return fmt.Sprintf("%s/%s@%d", value.TenantID, value.ID, value.Version)
}
