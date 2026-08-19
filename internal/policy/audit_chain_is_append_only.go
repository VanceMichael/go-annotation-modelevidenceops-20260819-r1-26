package policy

import "modelevidenceops/internal/fault"

func EvaluateAuditChainIsAppendOnly(ctx Context) (Result, error) {
	if ctx.TenantID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.audit_chain", "tenant is required")
	}
	if !ctx.Flags["previous_hash_matches"] {
		return deny("audit_chain", "audit chain predecessor does not match"), nil
	}
	return allow("audit chain predecessor  match"), nil
}
