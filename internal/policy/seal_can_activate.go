package policy

import "modelevidenceops/internal/fault"

func EvaluateSealCanActivate(ctx Context) (Result, error) {
	if ctx.TenantID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.seal_precondition", "tenant is required")
	}
	if !ctx.Flags["digest_verified"] || !ctx.Flags["custody_accepted"] {
		return deny("seal_precondition", "evidence seal requires a verified digest and accepted custody"), nil
	}
	return allow("evidence seal requires a verified digest and accepted custody"), nil
}
