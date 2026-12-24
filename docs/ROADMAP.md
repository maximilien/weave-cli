# Weave CLI roadmap

Updated 2026-12-13. Latest release: **v0.18.0**. The December 7 local gate measured
**85.45% statement coverage**; the preceding CI checkpoint was **85.09%** on
Linux. Correctness changes since v0.18.0 are not yet released.

MCP consolidation, retirement of weave-mcp, portable agent skill distribution,
and the 85% coverage checkpoint are complete. See the
[changelog](../CHANGELOG.md), [agent quickstart](AGENT_QUICKSTART.md), and
[archived plans](archive/planning-completed/2026-12/).

## Three-week target

Use the [December 7–27 delivery plan](PLAN.md), with December 28–31 reserved
for release verification and carryover decisions. Correctness and ingestion
come first; the larger production workstreams are stretch scope.

## Recommended next work

These priorities are sequenced in the delivery plan; dates remain targets.

1. **Resolve concrete correctness gaps.** Reproduce the demo backup validation
   failure in [#59](https://github.com/maximilien/weave-cli/issues/59). Verify the
   original cloud demo with a representative artifact. The RAG chain input
   mismatch and cancellation behavior are fixed and protocol-verified on
   December 7; see the [Week 1 audit](planning/WEEK1_CORRECTNESS_AUDIT.md).
2. **Finish ingestion resilience and visibility.** Batch ingestion, retries,
   processed-file tracking, and stack checkpoints already exist. Audit the
   remaining acceptance criteria in
   [#38](https://github.com/maximilien/weave-cli/issues/38) and
   [#64](https://github.com/maximilien/weave-cli/issues/64), then implement only
   missing pieces. The saved-progress status/watch command is implemented; process-liveness
   detection and broader dashboard acceptance remain in
   [#39](https://github.com/maximilien/weave-cli/issues/39).
3. **Finish advertised output and schema workflows.** Benchmark JSON/YAML
   stdout and file output are implemented; see the
   [output guide](guides/BENCHMARK_OUTPUT.md). Schema refinement now accepts feedback and saves revised suggestions;
   create-only Weaviate application now requires an explicit target and typed
   confirmation. Other backends and collection updates remain unsupported.
   See [schema suggestion guidance](guides/SCHEMA_SUGGESTIONS.md). These are concrete
   implementation gaps, not coverage targets.
4. **Validate product-level completeness before v1.0.** Reconcile the remaining
   help/alias/agent configuration requests with shipped behavior, verify image
   ingestion and PDF compatibility matrices, and review MCP tool parity with
   the CLI. Maintain the 80% coverage floor and add tests for changed behavior.

## Larger, optional production work

| Workstream | Existing foundation | Still tracked |
| --- | --- | --- |
| Cloud stack runtimes | EKS/GKE configuration types | End-to-end deployment support: [#60](https://github.com/maximilien/weave-cli/issues/60), [#61](https://github.com/maximilien/weave-cli/issues/61) |
| Stack TLS and secrets | MCP supports supplied TLS cert/key and bearer tokens | cert-manager, renewal, ingress, cloud secrets: [#62](https://github.com/maximilien/weave-cli/issues/62), Phase 2 plans |
| Production observability | Metrics endpoints and health infrastructure | Complete Grafana dashboards, alerting, and live backend wiring: [#63](https://github.com/maximilien/weave-cli/issues/63) |
| Production data protection | CLI backup/restore, remote storage, stack backup code | Scheduling, cloud scope, point-in-time recovery and validation: [#65](https://github.com/maximilien/weave-cli/issues/65), [#59](https://github.com/maximilien/weave-cli/issues/59) |

These broader issues are partly implemented. Their titles are not evidence that
nothing exists, and existing primitives are not evidence that their full scope
is complete. Retain them until the remaining acceptance criteria are verified.

## Open issue review

There are **16 open issues and no open PRs** as verified on December 13. In addition to
the linked items, testing requests [#8](https://github.com/maximilien/weave-cli/issues/8)
and [#21](https://github.com/maximilien/weave-cli/issues/21), v1.0 audit
[#16](https://github.com/maximilien/weave-cli/issues/16), documentation/media
[#15](https://github.com/maximilien/weave-cli/issues/15), agent configuration
[#14](https://github.com/maximilien/weave-cli/issues/14), help tips
[#12](https://github.com/maximilien/weave-cli/issues/12), and aliases/help
[#11](https://github.com/maximilien/weave-cli/issues/11) need acceptance review.
No issue was closed solely because it was old or a related feature shipped.

For concrete code markers, review `src/cmd/eval/benchmark.go`,
`src/cmd/schema/suggest.go`, `src/cmd/serve/serve.go`, and adapter TODOs in
OpenSearch, Redis, and Pinecone. Some markers may be stale: inspect behavior
before treating each as a new feature request.

## Delivery gates

Use [AGENTS.md](../AGENTS.md) for local validation and dependency policy,
[coverage guidance](tests/COVERAGE_PLAN.md) for measurements, and the
[release checklist](releases/RELEASE_CHECKLIST.md) when preparing a release.
Do not equate aggregate coverage with complete integration validation.

## December 13 audit and immediate priorities

Remote main is synchronized; GitHub confirms 16 open issues and no open PRs.
Scheduled Security runs failed December 11–13; inspect and resolve the failure
before release work. The December 13 scan reports five reachable standard-library
vulnerabilities, with fixes in Go 1.26.12; it also lists x/net fixes in v0.64.0.
Align the Go toolchain and workflows, review dependency updates, and rerun the
vulnerability scan. Evidence: [Security run](https://github.com/maximilien/weave-cli/actions/runs/49126264566).
The December 7 coverage figure above is historical, not
a new December 13 measurement.

Security remediation is committed: Go toolchain/CI pins are 1.26.12, x/net is
v0.64.0, and `govulncheck ./...` reports zero reachable vulnerabilities.
Two module-level advisories remain in code not called by this project.
Remote CI must verify the pushed remediation.

Next today: obtain a representative #59 backup/error, and select
remaining ING-01 batch-sidecar acceptance fixtures from the Week 1 audit.
Stack checkpoint identity guards shipped on December 14, followed by batch
sidecar guards on December 15. Legacy or changed inputs are rejected before
files are skipped. Stable backend server identity and partial-write retry safety
remain open. Atomic checkpoint/sidecar replacement shipped December 16;
state-save failures now fail batch files or stop stack ingestion as of
December 18. Exactly-once recovery remains open. Batch backend-write reporting is wired
as of December 15, including partial-failure sidecar/retry protection; see the
audit follow-up. Carry the uncompleted issue
acceptance review and production-slice selection into Week 2 explicitly.

December 14–20: implement destination/source-scoped resume (ING-01), truthful
reporting (ING-02), atomic checkpoints (ING-03), then safe retries/cancellation
(ING-04). Build status/watch only after persisted state is reliable. Structured
benchmark output and schema workflows follow as capacity allows; cloud runtime
expansion remains stretch scope. See [the delivery plan](PLAN.md).

Archived this review: completed MCP consolidation evidence. The migration entry
point retains operational HTTP guidance. Week 1, Phase 2, and runtime validation
plans remain active because unresolved acceptance criteria are documented.

## December 19 ingestion checkpoint

Batch/stack cancellation and interruptible retry, restart, readiness, and
persistence waits are implemented. Commands accept caller cancellation and
Ctrl-C, stop starting queued work, and report canceled batch runs with nonzero
status. See the [audit follow-up](planning/WEEK1_CORRECTNESS_AUDIT.md).
Saved-progress status/watch shipped December 20; process liveness remains
unknown. See [status usage](guides/INGESTION_STATUS.md). Remaining ingestion
scope includes broader dashboard acceptance (#39), explicit
validation/dry-run/report interfaces, stable backend identity, and demonstrated
partial-write recovery. Completed writes still require reconciliation after
interruption; cancellation does not promise exactly-once semantics.

## December 24 live Weaviate validation

The [repeatable local workflow smoke](tests/WEAVIATE_LIVE_SMOKE.md) passes against
Weaviate 1.41.3: schema application, text/PDF ingestion, saved status/watch,
interruption with explicit partial-file reconciliation and resume, and plain/gzip
backup validation and restore. All 87 document IDs, complete native properties,
and vectors match; corrupt overwrite restore leaves the target intact.

Live testing fixed root CLI status registration and preservation of additional
native object properties during restore. Standalone generic batch images remain
unsupported; cloud incident #59, stack checkpoint demonstration, embedding
quality, and cross-backend native-property mapping remain open scope.
