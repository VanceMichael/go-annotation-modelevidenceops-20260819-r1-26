package policy

import "modelevidenceops/internal/fault"

func EvaluateWorkerRetryIsDue(ctx Context) (Result, error) {
	if ctx.TenantID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.retry_not_due", "tenant is required")
	}
	if ctx.Attempts >= ctx.MaxAttempts || ctx.Now.Before(ctx.Deadline) {
		return deny("retry_not_due", "delivery job is not eligible for another attempt"), nil
	}
	return allow("delivery job is not eligible for another attempt"), nil
}
