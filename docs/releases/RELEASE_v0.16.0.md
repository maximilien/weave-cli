# Weave CLI v0.16.0 — 86% Coverage Milestone

Release date: 2026-12-05. Previous release: v0.15.0.

This release closes the coverage campaign and establishes the baseline for the
next feature cycle. The recorded macOS checkpoint is **86.01% statement coverage**
(23,700 / 27,555) and **98.54% function coverage** (2,089 / 2,120).
These measurements describe Go statements and functions, not branch coverage.

## Reliability and security

- Close REPL executor and MCP resources when batch-file loading fails.
- Stop port-forward signal handling and its waiting goroutine after command exit.
- Use registered Milvus adapters for stack collection reset.
- Preserve buffered configuration prompt input and configured mock collections.
- Avoid MCP stderr shutdown deadlocks and surface race-test failures in local gates.
- Upgrade Go to 1.26.11, compression dependencies, and OpenTelemetry to address
  published vulnerabilities, including GO-2026-6974 in OpenTelemetry 1.47.0.

## Validation coverage

Expanded isolated tests across database protocols, semantic/hybrid search,
embedding providers, image storage, ingestion, backups, configuration, agents,
evaluation, and command lifecycles. Fixtures use temporary filesystem state,
local HTTP servers, protocol mocks, and temporary executables.

## Downloads and compatibility

Release binaries target Linux amd64/arm64, macOS amd64/arm64, and Windows amd64.
Verify downloads against `checksums.txt`. Native OCR and Chroma support require
source builds; the release workflow uses OCR-free, Chroma-free builds.
No intentional breaking CLI or configuration changes are introduced.

The Codecov project target is capped at 100%; patch target remains 80%.
The local coverage result is the recorded measurement; platform totals differ.
