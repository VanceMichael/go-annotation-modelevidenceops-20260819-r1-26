package policy

import "modelevidenceops/internal/fault"

func EvaluateDisclosureExpiryIsValid(ctx Context) (Result, error) {
	if ctx.TenantID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.disclosure_expiry", "tenant is required")
	}
	if !ctx.ExpiresAt.After(ctx.Now) {
		return deny("disclosure_expiry", "disclosure deadline has expired"), nil
	}
	return allow("disclosure deadline has expired"), nil
}
