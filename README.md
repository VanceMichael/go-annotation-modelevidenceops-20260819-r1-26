# ModelEvidenceOps

ModelEvidenceOps is a pure Go backend for AI-model digital-evidence preservation and forensic examination collaboration. The theme is anchored to China News Service's 2026-08-19 11:29 rolling report “北京首例破坏人工智能模型刑事案件终审”. The application is not a generic document system: it preserves model artifacts, cryptographic identity, custody transfers, evidence seals, legal holds, examiner work, multi-review findings, court disclosure packages, retention decisions, immutable audit events, and durable delivery jobs.

The first public workflow receives an artifact, verifies its digest, activates a seal, records custody, and places the case under legal hold. The second assigns an examination, records findings, gathers independent review signatures, prepares a disclosure package, answers a court request, and tracks channel receipts. Corrections and withdrawals retain prior evidence and append compensating audit records.

SQLite migrations create related tables and constraints. Cross-entity commands use transactions, optimistic versions, scoped idempotency, an append-only custody chain, quorum checks, context propagation, and retryable workers. The service exposes structured errors, request IDs, health/readiness checks, and graceful shutdown.

Run with GOTOOLCHAIN=local go run ./cmd/server, then check /healthz and /readyz.
