package policy

import "modelevidenceops/internal/fault"

func EvaluateFindingNeedsIndependentReview(ctx Context) (Result, error) {
	if ctx.TenantID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.review_quorum", "tenant is required")
	}
	if ctx.Approvals < ctx.RequiredApprovals {
		return deny("review_quorum", "finding lacks the required independent review quorum"), nil
	}
	return allow("finding has the required independent review quorum"), nil
}
