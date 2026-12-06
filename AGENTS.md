# AGENTS.md

This file is the workflow index for coding agents working in `weave-cli`.
Keep it concise and update it when repository workflows or recurring gotchas
change.

## Maintenance

- Preserve unrelated worktree changes. Commit completed work incrementally in
  small, focused commits so dependency, test, tooling, and documentation
  changes remain independently reviewable.
- Do not wait to create one large commit at the end. Finish and validate each
  coherent piece, commit it, then make one consolidated push only after the
  complete local gate passes.
- Prefer canonical documentation under `docs/` over duplicating long guidance
  here. Keep remaining work in `docs/ROADMAP.md`; archive completed or superseded
  plans with their history, carrying unresolved scope forward explicitly.
- Record reusable diagnostics and workflow changes, not one-off incident notes.
- Shared team handoffs and recaps live at `~/Desktop/Maximilien AI LLC/docs/`:
  use `handoffs/` for handoffs and `recaps/` for weekly recaps.
- Create the team's weekly recap every Monday when possible, covering the
  requested reporting period and clearly separating observed outcomes from
  future checks.

## Default Validation

Run the standard local gate before handing off changes:

```bash
./lint.sh
./build.sh
./test.sh --coverage
```

- `./test.sh --coverage` defaults to the unit-test lane and writes
  `coverage.out`, `coverage.html`, and `coverage.txt` in the repository root.
- Go coverage does not report branch coverage. Treat 80% statement coverage as
  the target, report the current baseline, and improve low-coverage packages
  without weakening or excluding meaningful production code.
- Beginning with Day 22, advance the daily coverage checkpoint and Codecov
  project target by exactly one percentage point. Overshooting the day's
  checkpoint is acceptable, but do not skip the next daily percentage-point
  rung unless the user explicitly requests a faster cadence.
- Unit tests must isolate filesystem and environment state with `t.TempDir`,
  `t.Setenv`, or equivalent helpers. Do not depend on credentials from `.env`
  or write into the developer's home directory.
- `./lint.sh` runs verbose race tests with a five-minute per-package timeout;
  failures stop the gate. See `docs/tests/COVERAGE_PLAN.md` for diagnostics.
- Native OCR builds require Tesseract and Leptonica. Repository scripts derive
  compiler flags with `pkg-config`; cross-compiles use the OCR-free fallback.

## Agent Skill And MCP

- Canonical portable skill: `skills/weave-cli/`. Edit it there; repository
  discovery links under `.agents/skills/` and `.claude/skills/` share those files.
- Keep operating instructions and references inside the skill directory so the
  release ZIP works independently of a checkout. Setup docs live in
  `docs/AGENT_SKILL.md` and `docs/AGENT_QUICKSTART.md`.
- Use `weave mcp serve`; weave-mcp is archived. Preserve explicit external
  overrides when changing REPL/MCP configuration behavior.
- Release packaging includes `weave-cli-skill.zip` and its checksum alongside
  platform binaries. Validate ZIP layout, relative references, and discovery
  links; smoke-test the published binary's MCP initialization and tool discovery.
- Keep README, changelog, release notes, and agent quickstart aligned when
  changing CLI/MCP setup or skill installation. Check native client examples
  against official agent documentation before updating them.

## Go Dependencies And Security

- Keep the Go version aligned across `go.mod` and GitHub Actions workflows.
- After dependency changes, run `go mod tidy`, `go mod verify`, the default
  validation gate, and `govulncheck ./...` when available.
- Prefer released dependency versions. If a security fix requires a major
  client migration, update imports and exercise that integration's unit tests.
- Do not treat `go vet` or `go mod verify` as substitutes for a vulnerability
  database scan.

## Integration Tests

Use focused integration lanes when changing a vector database or external
service:

```bash
./test.sh integration --weaviate
./test.sh integration --milvus
./test.sh integration --mongodb
./test.sh integration --chroma
./test.sh integration --qdrant
./test.sh integration --neo4j
./test.sh integration --pinecone
./test.sh integration --mcp
```

Cloud-backed lanes require their documented credentials. Local service lanes
should skip clearly when the service is unavailable.
