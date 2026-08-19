package policy

import (
	"testing"
	"time"
)

func base() Context {
	now := time.Date(2026, 8, 19, 3, 0, 0, 0, time.UTC)
	return Context{TenantID: "tenant-a", Digest: "abc", ExpectedDigest: "abc", Version: 2, ExpectedVersion: 2, RequiredApprovals: 2, Approvals: 2, IndependentSources: 2, Attempts: 1, MaxAttempts: 5, Now: now, Deadline: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour), Flags: map[string]bool{"digest_verified": true, "custody_accepted": true, "current_seal": true, "prior_holder_signed": true, "seal_active": true, "examiner_active": true, "court_request_valid": true, "retention_expired": true, "scope_matches": true, "deadline_forwarded": true, "previous_hash_matches": true}}
}
func TestPolicyHappyPaths(t *testing.T) {
	ctx := base()
	checks := []func(Context) (Result, error){EvaluateArtifactDigestMatches, EvaluateSealCanActivate, EvaluateCustodyTransferPreservesChain, EvaluateExaminationCanStart, EvaluateFindingNeedsIndependentReview, EvaluateDisclosureNeedsCourtRequest, EvaluateRetentionAllowsDestruction, EvaluateIdempotencyScopeMatches, EvaluateOptimisticVersionMatches, EvaluateWorkerRetryIsDue, EvaluateContextDeadlineIsForwarded, EvaluateSourceIndependenceSatisfied, EvaluateDisclosureExpiryIsValid, EvaluateAuditChainIsAppendOnly}
	for _, check := range checks {
		result, err := check(ctx)
		if err != nil || !result.Allowed {
			t.Fatalf("unexpected policy failure: %+v %v", result, err)
		}
	}
}
func TestPolicyDenials(t *testing.T) {
	ctx := base()
	ctx.Digest = "wrong"
	r, _ := EvaluateArtifactDigestMatches(ctx)
	if r.Allowed || r.Code != "artifact_digest" {
		t.Fatal(r)
	}
	ctx = base()
	ctx.Approvals = 1
	r, _ = EvaluateFindingNeedsIndependentReview(ctx)
	if r.Allowed {
		t.Fatal(r)
	}
	ctx = base()
	ctx.Flags["legal_hold_active"] = true
	r, _ = EvaluateLegalHoldBlocksRelease(ctx)
	if r.Allowed {
		t.Fatal(r)
	}
}
