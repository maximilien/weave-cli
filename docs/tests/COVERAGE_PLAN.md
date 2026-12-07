# Go coverage guidance

## Week 1 local validation — 2026-12-07

Backup/RAG correctness changes passed the full local gate at **85.45% statement
coverage** (24,394 / 28,548). See the
[Week 1 audit](../planning/WEEK1_CORRECTNESS_AUDIT.md) for behavior, test evidence,
and integration limits. CI for this slice is checked after pushing.

## Previous CI-verified checkpoint — 2026-12-06

- Local statement coverage: **85.42%** (24,331 / 28,485).
- Linux CI statement coverage: **85.09%** (23,888 / 28,073).
- Local functions exercised: **98.07%** (2,136 / 2,178).
- MCP server: **71.69%** (628 / 876), up from 37.44% after 300 additional
  production statements were exercised by CRUD, validation, health, metrics,
  and HTTP error contract tests.

These measurements are from `ea5bf33`; Build, Test, Lint, and Security passed.
Go reports statement/function coverage, not branch coverage. Platform totals
can differ. The 85% checkpoint is on main after v0.18.0, not in that release.

The completed daily campaign, historical baselines, and milestones live in the
[coverage archive](../archive/planning-completed/2026-12/COVERAGE_CAMPAIGN_2026.md).

## Validation and maintenance

Run `./lint.sh`, `./build.sh`, and `./test.sh --coverage` before a consolidated
push. The coverage command defaults to the unit lane and writes `coverage.out`,
`coverage.html`, and `coverage.txt` in the repository root.

Maintain at least **80% overall statement coverage**. Prefer tests that verify
user-facing behavior, backend inputs, cancellation, pagination, and failures.
Do not exclude meaningful production code, weaken tests, or rely on live
credentials to move a percentage. Keep filesystem/environment state isolated.
Use focused integration lanes for changed external-service behavior; aggregate
unit coverage does not establish complete backend compatibility.

Record statement counts and platform when advancing a checkpoint. Preserve the
one-point daily cadence unless the user requests otherwise. Codecov's project
target is already capped at 100%; retain the cap and 80% patch target.
Confirm Build, Test, Lint, and Security on the exact pushed commit before
calling a checkpoint CI-verified.

## Local gate diagnostics

`./lint.sh` locates installed Go tools in `GOBIN` (or the first `GOPATH/bin`).
Race tests run verbosely with a five-minute per-package timeout; failures stop
the gate. Cold race-instrumented compilation can take time before test output;
the per-package timeout does not bound compilation.

For a timeout, inspect goroutine stacks and reproduce with
`go test -race -v -count=1 -timeout=60s ./src/pkg/<package>` using the same native
build flags as the repository scripts. Native OCR flags come from `pkg-config`
for Tesseract and Leptonica. In shutdown code, never wait for a reader goroutine
while holding a mutex that reader needs to finish.

After dependency changes, also run `go mod tidy`, `go mod verify`, and
`govulncheck ./...` when available. Neither vet nor checksum verification is a
vulnerability database scan. See [AGENTS.md](../../AGENTS.md).
