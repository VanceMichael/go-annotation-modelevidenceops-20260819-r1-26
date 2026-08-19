package policy

import "modelevidenceops/internal/fault"

func EvaluateContextDeadlineIsForwarded(ctx Context) (Result, error) {
	if ctx.TenantID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.context_deadline", "tenant is required")
	}
	if !ctx.Flags["deadline_forwarded"] {
		return deny("context_deadline", "repository deadline was not propagated"), nil
	}
	return allow("repository deadline was not propagated"), nil
}
