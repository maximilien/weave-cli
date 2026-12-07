# Planning documents

Updated 2026-12-06. Use the [roadmap](../ROADMAP.md) for current priorities.
MCP consolidation and skill delivery shipped in v0.17.0/v0.18.0; main's coverage
checkpoint is 85.42% locally and 85.09% in Linux CI.

## Current evidence

- [Week 1 correctness and ingestion audit](WEEK1_CORRECTNESS_AUDIT.md): confirmed
  backup/RAG fixes, verification limits, and prioritized ingestion gaps.

## Still open or requiring validation

- [Phase 2 checklist](PHASE_2_ITEMS.md) and
  [stack production plan](WEAVE_STACK_PHASE_2_PLAN.md): broader cloud,
  certificates, secrets, monitoring, and recovery scope. Historical dates and
  estimates are not a current schedule; reconcile checked items with code.
- [Multi-VDB stack plan](MULTI_VDB_SUPPORT_PLAN.md): validate remaining backend
  support; do not confuse CLI adapter support with stack deployment support.
- [Pre-Phase 2 validation](PRE_PHASE_2_VALIDATION.md) and
  [Minikube results](MINIKUBE_VALIDATION_RESULTS.md): runtime/environment checks
  are not closed by unit coverage or prior local results.

## Archived completed work

The [December archive](../archive/planning-completed/2026-12/) preserves the
shipped backup design, completed v0.10.2 audit, previous planning index,
release/coverage campaign checklists, and superseded standalone MCP gap plan.
Operational backup instructions remain in the
[backup/restore guide](../guides/BACKUP_RESTORE.md).
