package idempotency

import (
	"fmt"
	"modelevidenceops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusReserved  Status = "reserved"
	StatusCompleted Status = "completed"
	StatusExpired   Status = "expired"
)

type IdempotencyKey struct {
	ID          string            `json:"id"`
	TenantID    string            `json:"tenant_id"`
	Scope       string            `json:"scope"`
	RequestHash string            `json:"request_hash"`
	Status      Status            `json:"status"`
	Version     int64             `json:"version"`
	Labels      map[string]string `json:"labels"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func (value IdempotencyKey) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fault.New(fault.CodeInvalid, "idempotency.validate", "id is required")
	}
	if strings.TrimSpace(value.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "idempotency.validate", "tenant is required")
	}
	if strings.TrimSpace(value.Scope) == "" {
		return fault.New(fault.CodeInvalid, "idempotency.validate", "Scope is required")
	}
	if strings.TrimSpace(value.RequestHash) == "" {
		return fault.New(fault.CodeInvalid, "idempotency.validate", "RequestHash is required")
	}
	if !value.Status.Valid() {
		return fault.New(fault.CodeInvalid, "idempotency.validate", "status is invalid")
	}
	if value.Version < 1 {
		return fault.New(fault.CodeInvalid, "idempotency.validate", "version must be positive")
	}
	if value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "idempotency.validate", "timestamps are required")
	}
	if value.UpdatedAt.Before(value.CreatedAt) {
		return fault.New(fault.CodeInvalid, "idempotency.validate", "updated time precedes creation")
	}
	for key, value := range value.Labels {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "idempotency.validate", "labels must have non-empty keys and values")
		}
	}
	return nil
}

func (status Status) Valid() bool {
	switch status {
	case StatusReserved, StatusCompleted, StatusExpired:
		return true
	default:
		return false
	}
}

func (value IdempotencyKey) String() string {
	return fmt.Sprintf("%s/%s@%d", value.TenantID, value.ID, value.Version)
}
