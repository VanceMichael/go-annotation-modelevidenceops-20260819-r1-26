package policy

import "modelevidenceops/internal/fault"

func EvaluateIdempotencyScopeMatches(ctx Context) (Result, error) {
	if ctx.TenantID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.idempotency_scope", "tenant is required")
	}
	if !ctx.Flags["scope_matches"] {
		return deny("idempotency_scope", "idempotency key belongs to a different request scope"), nil
	}
	return allow("idempotency key belongs to a different request scope"), nil
}
