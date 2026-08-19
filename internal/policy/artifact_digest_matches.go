package policy

import "modelevidenceops/internal/fault"

func EvaluateArtifactDigestMatches(ctx Context) (Result, error) {
	if ctx.TenantID == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.artifact_digest", "tenant is required")
	}
	if ctx.Digest != ctx.ExpectedDigest {
		return deny("artifact_digest", "artifact digest does not match the submitted manifest"), nil
	}
	return allow("artifact digest  match the submitted manifest"), nil
}
