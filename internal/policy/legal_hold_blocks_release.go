package policy

import "modelevidenceops/internal/fault"

func EvaluateLegalHoldBlocksRelease(ctx Context) (Result, error) {
	if ctx.TenantID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.legal_hold", "tenant is required")
	}
	if ctx.Flags["legal_hold_active"] {
		return deny("legal_hold", "active legal hold blocks artifact release"), nil
	}
	return allow("active legal hold permits artifact release"), nil
}
