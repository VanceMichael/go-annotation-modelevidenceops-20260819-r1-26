package audit

import (
	"fmt"
	"modelevidenceops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusRecorded Status = "recorded"
	StatusExported Status = "exported"
	StatusArchived Status = "archived"
)

type AuditEvent struct {
	ID        string            `json:"id"`
	TenantID  string            `json:"tenant_id"`
	ActorID   string            `json:"actor_i_d"`
	Action    string            `json:"action"`
	Status    Status            `json:"status"`
	Version   int64             `json:"version"`
	Labels    map[string]string `json:"labels"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func (value AuditEvent) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fault.New(fault.CodeInvalid, "audit.validate", "id is required")
	}
	if strings.TrimSpace(value.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "audit.validate", "tenant is required")
	}
	if strings.TrimSpace(value.ActorID) == "" {
		return fault.New(fault.CodeInvalid, "audit.validate", "ActorID is required")
	}
	if strings.TrimSpace(value.Action) == "" {
		return fault.New(fault.CodeInvalid, "audit.validate", "Action is required")
	}
	if !value.Status.Valid() {
		return fault.New(fault.CodeInvalid, "audit.validate", "status is invalid")
	}
	if value.Version < 1 {
		return fault.New(fault.CodeInvalid, "audit.validate", "version must be positive")
	}
	if value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "audit.validate", "timestamps are required")
	}
	if value.UpdatedAt.Before(value.CreatedAt) {
		return fault.New(fault.CodeInvalid, "audit.validate", "updated time precedes creation")
	}
	for key, value := range value.Labels {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "audit.validate", "labels must have non-empty keys and values")
		}
	}
	return nil
}

func (status Status) Valid() bool {
	switch status {
	case StatusRecorded, StatusExported, StatusArchived:
		return true
	default:
		return false
	}
}

func (value AuditEvent) String() string {
	return fmt.Sprintf("%s/%s@%d", value.TenantID, value.ID, value.Version)
}
