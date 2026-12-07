# Three-week delivery plan

Created 2026-12-06. Working window: **December 7–27, 2026**, with
**December 28–31** reserved for release verification and carryover decisions.
The goal is to address the [remaining roadmap](ROADMAP.md) before year-end;
these are targets, not a promise that every cloud workstream fits three weeks.

Prioritize correctness and complete existing workflows before expanding cloud
scope. Preserve at least 80% overall statement coverage and avoid regressions
from the current 85.42% local / 85.09% Linux CI baseline. Owners and effort
estimates remain unassigned; revise scope after the first week's findings.

## Week 1 — December 7–13: correctness and scope

December 7 evidence: [correctness fixes and ingestion audit](planning/WEEK1_CORRECTNESS_AUDIT.md).
Local backup payload/vector/compression/integrity defects are fixed. The
original #59 cloud incident remains open pending a representative artifact or
demo run.
RAG handoff/cancellation is verified through actual local completion requests.
The ingestion matrix identifies safety and reporting gaps for the next slices.

- [ ] Reproduce the demo-created backup validation failure
  ([#59](https://github.com/maximilien/weave-cli/issues/59)); fix it or document
  the exact remaining failure with a minimal fixture. Verify create, validate,
  restore, and post-restore counts/content. Include corrupt-backup rejection.
- [x] Reproduce the reported multi-agent RAG input/completion problem using
  local completion fixtures. Verify that later agents receive compatible input
  and actually execute; cover failure propagation and cancellation.
- [x] Audit implemented ingestion behavior against
  [#38](https://github.com/maximilien/weave-cli/issues/38) and
  [#64](https://github.com/maximilien/weave-cli/issues/64). Record which resume,
  checkpoint, retry, deduplication, validation, and reporting requirements
  already pass and identify the smallest remaining implementation slices.
- [ ] Review all 16 issues from the December 6 snapshot against acceptance
  criteria. Close only verified completed work; retain unresolved scope.
- [ ] Choose the Week 3 production slice after checking access, test environments,
  and dependencies. Default to local observability if cloud validation is not
  available; do not start EKS and GKE in parallel by default.

**Exit criteria:** reproducible correctness fixtures, fixes merged where feasible,
explicit remaining ingestion scope, and an evidence-based issue checklist.
Do not carry an unverified “fixed” claim into Week 2.

## Week 2 — December 14–20: complete user workflows

- [ ] Implement missing ingestion resilience from Week 1. Exercise an interrupted
  run, restart/resume, repeated failures, duplicate avoidance, and partial-failure
  exit/report behavior. Ensure retrying does not silently duplicate documents.
- [ ] Implement the live ingestion status workflow in
  [#39](https://github.com/maximilien/weave-cli/issues/39), starting with bounded
  status output and adding watch mode with clean cancellation. State clearly
  what a restarted process can recover from persisted state.
- [ ] Replace benchmark JSON/YAML placeholder output with parseable structured
  results. Verify fields and failure behavior rather than matching console text.
- [ ] Finish schema refinement/application or explicitly narrow the exposed
  workflow to supported behavior. Verify target selection, user authorization,
  and backend failures before applying a schema.
- [ ] Update CLI help, agent skill references, and MCP/CLI parity notes for changed
  operations. Keep missing MCP tools as explicit follow-up scope.

**Exit criteria:** an ingestion/resume/status demonstration, structured benchmark
output, a truthful schema workflow, regression tests, and updated usage examples.
If Week 1 correctness fixes remain open, prioritize them over new status UI.

## Week 3 — December 21–27: production slice and release readiness

- [ ] Complete one bounded production slice selected in Week 1:
  observability ([#63](https://github.com/maximilien/weave-cli/issues/63)),
  recovery ([#65](https://github.com/maximilien/weave-cli/issues/65)), or one cloud
  runtime ([#60](https://github.com/maximilien/weave-cli/issues/60) /
  [#61](https://github.com/maximilien/weave-cli/issues/61)). Record the chosen
  acceptance criteria before implementation.
- [ ] For observability: wire real backend health where missing, verify emitted
  metrics, and demonstrate a dashboard/alert path. For recovery: demonstrate
  backup creation and restoration plus the selected scheduling/cloud behavior.
  For cloud: demonstrate deployment, connectivity, and teardown in the selected
  environment. Do not claim an entire broad issue complete from one slice.
- [ ] Run a representative PDF/image ingestion compatibility matrix
  ([#8](https://github.com/maximilien/weave-cli/issues/8),
  [#21](https://github.com/maximilien/weave-cli/issues/21)); record actual tested
  backends, formats, prerequisites, and skips.
- [ ] Reconcile help/alias/agent requests (#11, #12, #14), documentation/media
  (#15), and the v1.0 audit (#16) with shipped behavior. Fix small verified gaps;
  record larger work explicitly rather than marking it complete.
- [ ] Freeze the candidate scope, refresh README/quickstart/skill/release notes,
  and run the full local and CI gates plus focused integration lanes.

**Exit criteria:** one demonstrated production improvement, a compatibility
report, a release candidate, and a clearly scoped carryover list. A v1.0 label
requires its stability criteria; it is not automatic on December 27.

## December 28–31: release and carryover buffer

- [ ] Resolve candidate blockers before adding features.
- [ ] Follow the [release checklist](releases/RELEASE_CHECKLIST.md): publish from
  a green commit, verify binary/skill checksums, validate the extracted skill,
  and smoke-test the published MCP binary.
- [ ] Record delivered versus deferred scope and archive completed plans.
  Keep remaining issues and their acceptance criteria on the roadmap.

## Stretch scope and dependencies

Full EKS **and** GKE support, cert-manager/automatic renewal and cloud secrets
([#62](https://github.com/maximilien/weave-cli/issues/62)), complete Grafana
coverage/alerting, scheduled cloud backups, and point-in-time recovery are
**stretch scope**. Their foundations exist, but end-to-end completion is not
established. Prioritize one dependency chain rather than assuming all fit.

Cloud work requires suitable accounts, credentials, infrastructure authorization,
and a teardown plan. Local mock tests cannot establish deployment readiness.
Certificate automation depends on the chosen deployment/ingress environment;
recovery features depend on a verified backup/restore baseline.

## Working cadence and definition of done

At each week's start, select the smallest reviewable slices. At its end, record
observed outcomes, demo/test evidence, blockers, and the next week's adjustments
here.

For each slice: preserve unrelated changes, add meaningful isolated tests,
commit incrementally, and run `./lint.sh`, `./build.sh`, and
`./test.sh --coverage` before a consolidated push. Verify relevant CI and service
lanes; keep dependencies and vulnerability checks current. Close an issue only
when its acceptance criteria are evidenced, and document any explicit scope
reduction. See [AGENTS.md](../AGENTS.md).

Completed historical checklists remain in the
[archive](archive/planning-completed/2026-12/). The
[roadmap](ROADMAP.md) remains the canonical inventory; this plan sequences it.
