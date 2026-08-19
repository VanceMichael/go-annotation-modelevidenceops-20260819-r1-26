package review

import (
	"fmt"
	"modelevidenceops/internal/fault"
	"strings"
	"time"
)

type Status string

const (
	StatusRequested Status = "requested"
	StatusApproved  Status = "approved"
	StatusRejected  Status = "rejected"
	StatusRevoked   Status = "revoked"
)

type ReviewSignature struct {
	ID         string            `json:"id"`
	TenantID   string            `json:"tenant_id"`
	ObjectID   string            `json:"object_i_d"`
	ReviewerID string            `json:"reviewer_i_d"`
	Status     Status            `json:"status"`
	Version    int64             `json:"version"`
	Labels     map[string]string `json:"labels"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

func (value ReviewSignature) Validate() error {
	if strings.TrimSpace(value.ID) == "" {
		return fault.New(fault.CodeInvalid, "review.validate", "id is required")
	}
	if strings.TrimSpace(value.TenantID) == "" {
		return fault.New(fault.CodeInvalid, "review.validate", "tenant is required")
	}
	if strings.TrimSpace(value.ObjectID) == "" {
		return fault.New(fault.CodeInvalid, "review.validate", "ObjectID is required")
	}
	if strings.TrimSpace(value.ReviewerID) == "" {
		return fault.New(fault.CodeInvalid, "review.validate", "ReviewerID is required")
	}
	if !value.Status.Valid() {
		return fault.New(fault.CodeInvalid, "review.validate", "status is invalid")
	}
	if value.Version < 1 {
		return fault.New(fault.CodeInvalid, "review.validate", "version must be positive")
	}
	if value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "review.validate", "timestamps are required")
	}
	if value.UpdatedAt.Before(value.CreatedAt) {
		return fault.New(fault.CodeInvalid, "review.validate", "updated time precedes creation")
	}
	for key, value := range value.Labels {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "review.validate", "labels must have non-empty keys and values")
		}
	}
	return nil
}

func (status Status) Valid() bool {
	switch status {
	case StatusRequested, StatusApproved, StatusRejected, StatusRevoked:
		return true
	default:
		return false
	}
}

func (value ReviewSignature) String() string {
	return fmt.Sprintf("%s/%s@%d", value.TenantID, value.ID, value.Version)
}
