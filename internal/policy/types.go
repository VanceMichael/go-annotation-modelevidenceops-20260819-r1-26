package policy

import "time"

type Context struct {
	TenantID, CaseID, ArtifactID, ActorID, stringValue string
	Status, RelatedStatus                              string
	Digest, ExpectedDigest                             string
	Version, ExpectedVersion                           int64
	RequiredApprovals, Approvals                       int
	IndependentSources                                 int
	Attempts, MaxAttempts                              int
	Now, Deadline, ExpiresAt                           time.Time
	Flags                                              map[string]bool
	IDs                                                []string
}
type Result struct {
	Allowed       bool
	Code, Message string
	IDs           []string
}

func allow(message string) Result      { return Result{Allowed: true, Code: "ok", Message: message} }
func deny(code, message string) Result { return Result{Code: code, Message: message} }
