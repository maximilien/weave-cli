# Weave CLI roadmap

Updated 2026-12-06. Latest release: **v0.18.0**. The December 7 local gate measured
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
   missing pieces. The standalone live ingestion status command remains
   [#39](https://github.com/maximilien/weave-cli/issues/39).
3. **Finish advertised output and schema workflows.** Benchmark JSON/YAML
   functions currently print “not yet implemented”; schema suggestion has
   unfinished interactive refinement/application paths. These are concrete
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

There are **16 open issues and no open PRs** as of this review. In addition to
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
