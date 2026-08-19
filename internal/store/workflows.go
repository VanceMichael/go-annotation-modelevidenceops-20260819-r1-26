package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"modelevidenceops/internal/fault"
	"time"
)

type CustodyEvent struct {
	TenantID, CaseID, ArtifactID, PreviousHash, ActorID string
	OccurredAt                                          time.Time
}

func (d *Database) AppendCustody(ctx context.Context, event CustodyEvent) (string, error) {
	if event.TenantID == "" || event.CaseID == "" || event.ArtifactID == "" || event.ActorID == "" || event.OccurredAt.IsZero() {
		return "", fault.New(fault.CodeInvalid, "custody.append", "event is incomplete")
	}
	payload := event.TenantID + "|" + event.CaseID + "|" + event.ArtifactID + "|" + event.PreviousHash + "|" + event.ActorID + "|" + event.OccurredAt.UTC().Format(time.RFC3339Nano)
	digest := sha256.Sum256([]byte(payload))
	hash := hex.EncodeToString(digest[:])
	err := d.WithTx(ctx, func(tx *sql.Tx) error {
		var latest string
		err := tx.QueryRowContext(ctx, "SELECT event_hash FROM custody_chain WHERE tenant_id=? AND artifact_id=? ORDER BY id DESC LIMIT 1", event.TenantID, event.ArtifactID).Scan(&latest)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		if err == nil && latest != event.PreviousHash {
			return fault.New(fault.CodeConflict, "custody.append", "custody predecessor changed")
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO custody_chain(tenant_id,case_id,artifact_id,previous_hash,event_hash,actor_id,occurred_at) VALUES(?,?,?,?,?,?,?)", event.TenantID, event.CaseID, event.ArtifactID, event.PreviousHash, hash, event.ActorID, event.OccurredAt.UTC().Format(time.RFC3339Nano))
		return err
	})
	return hash, err
}
func (d *Database) RecordReview(ctx context.Context, tenant, object, reviewer, role, decision string) error {
	if tenant == "" || object == "" || reviewer == "" || role == "" || decision == "" {
		return fault.New(fault.CodeInvalid, "review.record", "review is incomplete")
	}
	_, err := d.db.ExecContext(ctx, "INSERT INTO review_members(tenant_id,object_id,reviewer_id,role,decision,created_at) VALUES(?,?,?,?,?,strftime('%Y-%m-%dT%H:%M:%fZ','now'))", tenant, object, reviewer, role, decision)
	if err != nil {
		return fault.Wrap(fault.CodeConflict, "review.record", "reviewer already decided for this role", err)
	}
	return nil
}
func (d *Database) ReviewQuorum(ctx context.Context, tenant, object string) (int, error) {
	var count int
	err := d.db.QueryRowContext(ctx, "SELECT COUNT(DISTINCT role) FROM review_members WHERE tenant_id=? AND object_id=? AND decision='approved'", tenant, object).Scan(&count)
	return count, err
}
