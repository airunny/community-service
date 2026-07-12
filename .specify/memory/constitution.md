<!--
Sync Impact Report
- Version change: N/A -> 1.0.0
- Modified principles:
  - Template Principle 1 -> I. Contract-First API Governance
  - Template Principle 2 -> II. Channel Isolation by Design
  - Template Principle 3 -> III. Delivery Reliability and Idempotency
  - Template Principle 4 -> IV. Security and Sensitive Data Protection
  - Template Principle 5 -> V. Observability and Failure Transparency
- Added sections:
  - Engineering Constraints
  - Development Workflow and Quality Gates
- Removed sections:
  - Placeholder sections from template
- Templates requiring updates:
  - ✅ updated `.specify/templates/plan-template.md`
  - ✅ updated `.specify/templates/spec-template.md`
  - ✅ updated `.specify/templates/tasks-template.md`
  - ⚠ pending `.specify/templates/commands/*.md` (directory not present in repository)
  - ✅ updated runtime guidance docs (`README.md`) reference to constitution
- Follow-up TODOs:
  - TODO(COMMAND_TEMPLATES): add command templates directory if command-level rules are needed.
-->
# Channel Service Constitution

## Core Principles

### I. Contract-First API Governance
All externally visible behavior MUST be defined in Proto contracts under `api/protos`
before business logic is merged. HTTP/GRPC/OpenAPI generated artifacts MUST be regenerated
from proto definitions in the same change set. Breaking contract changes MUST include
migration notes and compatibility impact in the spec and plan.

### II. Channel Isolation by Design
Channel-specific behavior (such as SMS, Email, and future channels) MUST be isolated by
explicit channel type, configuration, and data filtering. Product keys, template mappings,
and dispatch parameters MUST NOT be shared implicitly across channels. Any new channel MUST
reuse common abstractions while preserving strict channel boundaries.

### III. Delivery Reliability and Idempotency
All touch delivery paths MUST be safe under retries and partial failures. Write paths MUST
use stable business identifiers and idempotent semantics where applicable. Asynchronous
flows MUST define error handling behavior explicitly (retry, drop, compensate, alert), and
failure mode decisions MUST be documented in feature specifications.

### IV. Security and Sensitive Data Protection
Authentication and authorization checks MUST be explicit on every management or callback
entry point. Sensitive fields (tokens, session headers, PII such as phone/email) MUST be
masked or omitted from logs. Callback and upstream interactions SHOULD include authenticity
verification, and any exceptions MUST be justified in design docs.

### V. Observability and Failure Transparency
Every upstream request and asynchronous operation MUST produce traceable logs with request
context identifiers. Failures MUST be surfaced as typed errors instead of being silently
ignored, except where explicit at-most-once behavior is documented and monitored. New
features MUST define measurable operational signals (error counts, retry counts, drop
events, and latency).

## Engineering Constraints

- Runtime stack MUST remain Go + Kratos microservice architecture.
- API contracts MUST remain proto-based with generated GRPC/HTTP/OpenAPI outputs.
- Shared persistence model `template_mapping` is authoritative for channel template mappings;
  channel extensions MUST be represented via `channel` classification, not schema forks.
- Upstream integration code MUST enforce bounded timeouts and avoid unbounded retries.
- Configuration keys for channel-specific products MUST stay separated (`products`,
  `email_products`, etc.) and be selected by channel-aware logic only.

## Development Workflow and Quality Gates

- Feature work MUST start from `/speckit.specify` + `/speckit.plan` outputs that include a
  constitution compliance check.
- Implementation plans MUST list contract updates, channel impact, security impact, and
  reliability impact when relevant.
- Task breakdowns MUST include contract regeneration tasks when proto files change.
- Before merge, changes MUST pass formatting and linting for modified files; if full test
  execution is blocked by environment constraints, that limitation MUST be reported.
- Code review MUST verify: contract compatibility, channel isolation correctness, and no
  sensitive data leakage in logs.

## Governance

This constitution supersedes conflicting local practices and templates. Amendments MUST be
submitted with: (1) rationale, (2) impacted principles/sections, (3) migration or adoption
steps, and (4) version bump classification.

Versioning policy for this constitution uses semantic versioning:
- MAJOR: incompatible governance changes or principle redefinitions/removals.
- MINOR: new principle/section or materially expanded mandatory guidance.
- PATCH: clarifications, wording improvements, typo fixes, and non-semantic edits.

Compliance review is REQUIRED in planning and code review. Any deliberate deviation MUST be
recorded in the plan under a dedicated constitution exception note and approved by project
maintainers.

**Version**: 1.0.0 | **Ratified**: 2026-04-01 | **Last Amended**: 2026-04-01
