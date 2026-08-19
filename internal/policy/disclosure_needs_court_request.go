package policy

import "modelevidenceops/internal/fault"

func EvaluateDisclosureNeedsCourtRequest(ctx Context) (Result, error) {
	if ctx.TenantID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.court_request", "tenant is required")
	}
	if !ctx.Flags["court_request_valid"] {
		return deny("court_request", "disclosure requires a validated court request"), nil
	}
	return allow("disclosure requires a validated court request"), nil
}
