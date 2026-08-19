package legalhold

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
	StatusReleased Status = "released"
	StatusExpired  Status = "expired"
)

type LegalHold struct {
	ID        string            `json:"id"`
	TenantID  string            `json:"tenant_id"`
	CaseID    string            `json:"case_i_d"`
	Authority string            `json:"authority"`
	Status    Status            `json:"status"`
	Version   int64             `json:"version"`
	Labels    map[string]string `json:"labels"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func (value LegalHold) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fault.New(fault.CodeInvalid, "legalhold.validate", "id is required")
	}
	if strings.TrimSpace(value.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "legalhold.validate", "tenant is required")
	}
	if strings.TrimSpace(value.CaseID) == "" {
		return fault.New(fault.CodeInvalid, "legalhold.validate", "CaseID is required")
	}
	if strings.TrimSpace(value.Authority) == "" {
		return fault.New(fault.CodeInvalid, "legalhold.validate", "Authority is required")
	}
	if !value.Status.Valid() {
		return fault.New(fault.CodeInvalid, "legalhold.validate", "status is invalid")
	}
	if value.Version < 1 {
		return fault.New(fault.CodeInvalid, "legalhold.validate", "version must be positive")
	}
	if value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "legalhold.validate", "timestamps are required")
	}
	if value.UpdatedAt.Before(value.CreatedAt) {
		return fault.New(fault.CodeInvalid, "legalhold.validate", "updated time precedes creation")
	}
	for key, value := range value.Labels {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "legalhold.validate", "labels must have non-empty keys and values")
		}
	}
	return nil
}

func (status Status) Valid() bool {
	switch status {
	case StatusDraft, StatusActive, StatusReleased, StatusExpired:
		return true
	default:
		return false
	}
}

func (value LegalHold) String() string {
	return fmt.Sprintf("%s/%s@%d", value.TenantID, value.ID, value.Version)
}
