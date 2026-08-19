package policy

import "modelevidenceops/internal/fault"

func EvaluateSourceIndependenceSatisfied(ctx Context) (Result, error) {
	if ctx.TenantID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.source_independence", "tenant is required")
	}
	if ctx.IndependentSources < 2 {
		return deny("source_independence", "claim does not have two independent sources"), nil
	}
	return allow("claim  have two independent sources"), nil
}
