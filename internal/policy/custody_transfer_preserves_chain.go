package policy

import "modelevidenceops/internal/fault"

func EvaluateCustodyTransferPreservesChain(ctx Context) (Result, error) {
	if ctx.TenantID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.custody_chain", "tenant is required")
	}
	if !ctx.Flags["current_seal"] || !ctx.Flags["prior_holder_signed"] {
		return deny("custody_chain", "custody transfer must reference the current seal and prior holder"), nil
	}
	return allow("custody transfer must reference the current seal and prior holder"), nil
}
