package policy

import "modelevidenceops/internal/fault"

func EvaluateRetentionAllowsDestruction(ctx Context) (Result, error) {
	if ctx.TenantID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.retention_hold", "tenant is required")
	}
	if ctx.Flags["legal_hold_active"] || !ctx.Flags["retention_expired"] {
		return deny("retention_hold", "retention policy or hold blocks destruction"), nil
	}
	return allow("retention policy or hold permits destruction"), nil
}
