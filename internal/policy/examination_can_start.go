package policy

import "modelevidenceops/internal/fault"

func EvaluateExaminationCanStart(ctx Context) (Result, error) {
	if ctx.TenantID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.examination_precondition", "tenant is required")
	}
	if !ctx.Flags["seal_active"] || !ctx.Flags["examiner_active"] {
		return deny("examination_precondition", "examination requires sealed evidence and an active examiner"), nil
	}
	return allow("examination requires sealed evidence and an active examiner"), nil
}
