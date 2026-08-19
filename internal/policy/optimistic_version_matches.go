package policy

import "modelevidenceops/internal/fault"

func EvaluateOptimisticVersionMatches(ctx Context) (Result, error) {
	if ctx.TenantID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.version_conflict", "tenant is required")
	}
	if ctx.Version != ctx.ExpectedVersion {
		return deny("version_conflict", "record version changed"), nil
	}
	return allow("record version changed"), nil
}
