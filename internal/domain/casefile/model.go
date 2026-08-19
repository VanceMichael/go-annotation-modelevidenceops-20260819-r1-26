package casefile

import (
	"fmt"
	"modelevidenceops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusReceived  Status = "received"
	StatusSealed    Status = "sealed"
	StatusHeld      Status = "held"
	StatusExamining Status = "examining"
	StatusDisclosed Status = "disclosed"
	StatusClosed    Status = "closed"
)

type CaseFile struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	CaseNumber   string            `json:"case_number"`
	Jurisdiction string            `json:"jurisdiction"`
	Status       Status            `json:"status"`
	Version      int64             `json:"version"`
	Labels       map[string]string `json:"labels"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

func (value CaseFile) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fault.New(fault.CodeInvalid, "casefile.validate", "id is required")
	}
	if strings.TrimSpace(value.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "casefile.validate", "tenant is required")
	}
	if strings.TrimSpace(value.CaseNumber) == "" {
		return fault.New(fault.CodeInvalid, "casefile.validate", "CaseNumber is required")
	}
	if strings.TrimSpace(value.Jurisdiction) == "" {
		return fault.New(fault.CodeInvalid, "casefile.validate", "Jurisdiction is required")
	}
	if !value.Status.Valid() {
		return fault.New(fault.CodeInvalid, "casefile.validate", "status is invalid")
	}
	if value.Version < 1 {
		return fault.New(fault.CodeInvalid, "casefile.validate", "version must be positive")
	}
	if value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "casefile.validate", "timestamps are required")
	}
	if value.UpdatedAt.Before(value.CreatedAt) {
		return fault.New(fault.CodeInvalid, "casefile.validate", "updated time precedes creation")
	}
	for key, value := range value.Labels {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "casefile.validate", "labels must have non-empty keys and values")
		}
	}
	return nil
}

func (status Status) Valid() bool {
	switch status {
	case StatusReceived, StatusSealed, StatusHeld, StatusExamining, StatusDisclosed, StatusClosed:
		return true
	default:
		return false
	}
}

func (value CaseFile) String() string {
	return fmt.Sprintf("%s/%s@%d", value.TenantID, value.ID, value.Version)
}
