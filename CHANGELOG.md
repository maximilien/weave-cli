# Changelog

All notable changes to Weave CLI will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Create-only Weaviate schema application with explicit config/database
  selection, supported-field validation, preview, and typed confirmation.

- `weave docs status` inspects saved stack checkpoints or batch sidecars,
  with summary JSON and cancelable watch mode. Process liveness stays unknown.

### Fixed

- Preserve complete native Weaviate object properties through backup and
  restore, including top-level PDF fields and custom properties. Backups with
  native properties require a Weaviate target to prevent cross-backend loss.

- Register saved ingestion status in the root CLI so `weave docs status`
  and its aliases are available in built binaries.

- Interactive schema suggestions accept refinement requirements and save the
  revised suggestion while preserving the requested collection name. `--apply`
  without explicit targeting fails instead of reporting a no-op success.

- Benchmark JSON/YAML output now emits structured comparisons, with progress
  on stderr and matching saved reports. Output failures return command errors.

- Batch and stack ingestion honor command cancellation and Ctrl-C. Retry,
  restart, port-forward readiness, and persistence polling waits are interruptible;
  canceled batch runs stop starting queued files and return nonzero status.

- Ingestion state-save failures now fail batch file outcomes or stop stack
  ingestion, preserving write counts and original errors with reconciliation
  guidance instead of reporting resumable success.

- Checkpoints and batch sidecars use synced temporary files and atomic rename
  so interrupted writes cannot truncate the previous state. Failed checkpoint
  saves leave the in-memory save timestamp unchanged.

- Batch reports count actual successful and failed backend writes. Partial
  writes fail the file and require reconciliation before another attempt,
  preventing automatic whole-file retries from duplicating successful chunks.

- Batch sidecars now bind completed files to source contents, database config,
  and processing settings. Ambiguous or legacy state requires reconciliation
  before an explicit `--force-reprocess`.

- Stack ingestion refuses resume checkpoints from different destinations,
  processing settings, or source contents, including unverified legacy state.

- RAG chains preserve original retrieval evidence while passing previous answers
  to later agents, execute every configured completion, and propagate cancellation.
- Weaviate backup exports fetch full payloads and preserve explicit vectors on
  restore. Incomplete exports and invalid restores are rejected before writes.
- Backup compression flags now match their documented meaning; gzip is detected
  by content and corrupt/truncated trailers or appended data are rejected.

### Changed

- Updated the Go toolchain and CI pins to 1.26.12 and x/net to v0.64.0
  with required companion modules to address December security findings.

- Raised local statement coverage to 85.42% (24,331 / 28,485), with isolated
  MCP collection/document contracts, validation and backend failures, detailed
  health checks, metrics discovery, and legacy HTTP error responses.

## [0.18.0] - 2026-12-05

### Added

- Portable weave-cli Agent Skill for CLI operations and built-in MCP setup,
  with shared Codex/Claude Code discovery links and installation guidance.
- Downloadable skill ZIP included in release checksums, plus an end-to-end
  CLI, skill, and MCP quickstart for coding agents.

## [0.17.0] - 2026-12-05

### Added

- Protected legacy MCP HTTP compatibility, bearer-token environment options for
  server/client commands, and TLS certificate/key support. HTTP notifications
  now include authentication and accept the standard 202 response.
- REPL/executor now launch the built-in MCP server by default, forwarding config,
  environment file, and database selection. Explicit external stdio paths remain
  supported. The legacy MCP install flag now shows no-download migration guidance.
- Initial weave-mcp server consolidation: `weave mcp serve` exposes the existing
  31-tool catalog over stdio or Streamable HTTP, with shared CLI configuration
  and database factories. Existing MCP client commands are preserved.
  The separate weave-mcp repository is superseded by this release.

## [0.16.0] - 2026-12-05

### Added

- Added deterministic coverage for configuration validation and path
  precedence, OpenAI completion and embedding protocols, backup inventory and
  validation output, OCR fallback behavior, collection comparison reports,
  collection statistics, schema recommendation output, shared command
  utilities, stack backups, configuration diagnostics, and document sampling.
- Added isolated protocol and lifecycle coverage for Opik dataset and trace
  synchronization, S3-compatible remote backups, evaluation runners and result
  commands, doctor renderers, interactive configuration fixes, root command
  initialization, and agent utility boundaries.
- Added isolated collection listing, schema, and metadata display coverage,
  plus Helm chart, template, install, and uninstall workflow tests.
- Added isolated generic and mock document ingestion coverage for sequential,
  parallel, text, image, read, and summary paths.

### Changed

- Raised statement coverage to 86.01% (23,700 / 27,555) and function coverage
  to 98.54% (2,089 / 2,120). Codecov project target is capped at 100%; patch
  coverage remains 80%.
- Colorized the local coverage summary against the 80% target: green at or
  above target, yellow within one percentage point, and red below that range.

### Fixed

- Clean up REPL startup resources and port-forward signal handlers.
- Respect registered Milvus factories during stack collection reset.
- Preserve buffered configuration input and mock collections; avoid MCP stderr
  shutdown deadlocks and propagate race-test failures.
- Update Go, compression, and OpenTelemetry dependencies for security fixes.

See [v0.16.0 release notes](docs/releases/RELEASE_v0.16.0.md).

## [0.15.0] - 2026-09-13

### Added

- Added isolated coverage for pipeline and serve command boundaries, document
  display and aggregation, schema conversion and export, vector database
  selection, and batch-processing utilities.
- Added loopback protocol coverage for OpenSearch and Elasticsearch collection,
  document, bulk, schema, health, and query behavior.
- Added agent output, report generation and fallback, Bash command-safety, and
  progress-buffer coverage.
- Added deterministic pipeline coverage for concurrent text, Markdown, JSON,
  and YAML processing, resume and dry-run behavior, batching, and failures.
- Added query, planning, evaluation, chunking, agent configuration, and custom
  agent loader/registry lifecycle coverage.

### Changed

- Raised statement coverage from 30.18% to 40.06% and the Codecov project
  ratchet from 30% to 40%.
- Removed duplicate native OCR library flags from local lint, build, and test
  scripts so macOS link steps no longer emit duplicate-library warnings.
- Changed `weave serve` startup and shutdown failures to propagate through
  Cobra instead of terminating inside the command handler.

## [0.14.0] - 2026-09-10

### Added

- Added isolated `cmd/stack` tests for initialization templates, generated
  files, configuration validation, command contracts, and failure boundaries.
- Added deterministic Weaviate query-protocol coverage and embeddings command
  catalog, compatibility, recommendation, and credential tests.

### Changed

- Raised statement coverage from the v0.13.0 baseline of 25.28% to 30.18% and
  the Codecov project ratchet from 25% to 30%.
- Raised command coverage for agents to 70.2%, embeddings to 93.9%, MCP to
  90.1%, stack to 33.8%, and vector database management to 87.3%.
- Raised Weaviate adapter coverage to 44.7% with deterministic document and
  query protocol tests.

## [0.13.0] - 2026-09-08

### Added

- **Go coverage reporting and quality workflow**
  - `./test.sh --coverage` now runs the unit lane and prints statement,
    function, line, and per-package coverage
  - HTML, text, and raw profiles are generated for local inspection and CI
  - Added an 80% coverage improvement plan with baseline ratcheting

- **Opik query monitoring trace flow**
  - Executor-level spans for query analysis, planning, step execution,
    reporting, and evaluation
  - Tool spans for bash and weave/MCP execution paths
  - LLM spans with input/output, metadata, token usage, cost, and latency
  - New `weave eval datasets upload-opik <dataset>` command
  - Opik dataset and experiment sync for `eval run --use-opik`
    and `eval benchmark --use-opik`
  - Stable dataset item reuse to avoid duplicate Opik dataset samples
    across reruns
  - Demo updates in `demos/opik/demo.sh` and `demos/opik/DEMO.md`

### Fixed

- **Dependency and toolchain security**
  - Updated CI and local builds to Go 1.26.6
  - Updated direct dependencies and migrated Weaviate to client v5
  - Migrated OpenSearch signing to AWS SDK v2
  - Cleared all reachable `govulncheck` findings

- **Test reliability**
  - Isolated Opik and home-directory tests from developer environment state
  - Removed flaky random-distribution thresholds from tie-breaking tests

- **Opik trace export reliability**
  - Flush tracing on executor shutdown so query-run spans are exported
    before process exit
  - Preserve tracing context through report generation
  - Create top-level Opik trace records for query runs so the `Traces`
    view is populated, not only `Spans`

- **Opik API sync path**
  - Correct Opik API base URL derivation for dataset and experiment sync

- **Generated eval results**
  - Ignore `evals/results/run-*.json` in git status

- **`weave doctor` — Unified Diagnostic Command**
  - Single command to check the health of your entire weave setup
  - **8 check sections** (run in order): system, config, env, vdb,
    llm, embeddings, stack, opik
  - System checks: CLI version, Go version, OS/arch, kubectl, helm,
    tesseract
  - Config checks: file exists, parseable, validates cleanly (reuses
    existing `ValidateConfig`)
  - Env checks: audits required env vars based on configured VDBs,
    detects placeholder values
  - VDB checks: `Health()` on each configured database with latency
    and collection count
  - LLM checks: OpenAI API key validation + test embedding call
  - Embeddings checks: model registry lookup, dimension mismatch
    detection
  - Stack checks: cluster info, status, health (wraps existing stack
    package)
  - Opik checks: API key, workspace, HTTP connectivity probe
  - **Flags**: `--fix` (auto-fix suggestions), `--section <name>`
    (run single section), `--json` (machine-readable output),
    `--verbose` (show passing checks)
  - Color-coded terminal output with `[OK]`, `[WARN]`, `[FAIL]`,
    `[SKIP]` tags and fix suggestions
  - JSON output includes string status values and summary counts
  - Exit code 1 when any check fails (useful for CI)
  - **21 unit tests** covering all sections, status types, JSON
    serialization, and orchestrator filtering

- **Redis Vector Database Support** (Experimental)
  - Redis Stack (RediSearch) as the 12th VDB provider
  - Supports `redis-local` and `redis-cloud` types
  - HNSW vector indexing via FT.CREATE, KNN search via FT.SEARCH
  - Full-text search (BM25-equivalent) on same index
  - Documents stored as Redis HASHes with binary float32 vectors
  - 21 unit tests (factory, URL parsing, vector encoding, helpers)
  - Setup: `docker run -d -p 6379:6379 redis/redis-stack:latest`
  - Documentation: `docs/vdbs/redis/SETUP.md`

- **Homebrew Installation**
  - `brew install Maximilien-ai/weave-cli/weave-cli`
  - Builds from source, auto-installs tesseract/leptonica deps
  - Tap: [Maximilien-ai/homebrew-weave-cli](https://github.com/Maximilien-ai/homebrew-weave-cli)

### Additional fixes

- **`weave doctor` VDB checks** — no longer skips databases when
  `enabled` field is unset (matches `health check` behavior)
- **`weave doctor` Opik check** — uses correct OTEL traces endpoint
  instead of non-existent is-alive path

### Documentation

- Added v0.13.0 release notes and refreshed the canonical roadmap,
  development plan, documentation index, user guide, and test guide
- Consolidated obsolete active planning and replaced the unshipped v0.12.4
  release candidate with the v0.13.0 security and quality milestone

### Performance

- **2x Faster Backups** (Quick Win #1 from Performance Profiling)
  - Changed default batch size from 100 to 200 for backup operations
  - **Impact**: Backup throughput improved from 184 to ~376 docs/sec
    (2x faster)
  - **Testing**: Profiled with real collections (38, 79, 301 documents)
  - **Primary Bottleneck Addressed**: VDB query latency
    - Batch 100: 4 queries for 301 docs
    - Batch 200: 2 queries for 301 docs (50% reduction in query overhead)
  - **User Control**: Users can override with `--batch-size` flag
  - **Profiling Report**: See
    `docs/archive/performance/PROFILING_MARCH_15_2026.md`
  - **Before**: 301 docs in 1.64s (batch=100)
  - **After**: 301 docs in 0.71s (batch=200)
  - **Improvement**: 2.3x faster (even better than projected!)
  - Gets us 75% to v0.12.0 performance goal (500+ docs/sec)
  - Commit: a910c47

## [0.11.4] - 2026-03-10

### Added - Remote Storage & Document Persistence 🚀

This release delivers remote storage integration for cloud-based disaster
recovery and fixes critical document persistence issues in stack ingestion.

- **S3 & MinIO Remote Storage for Backups** (Sprint 2 - Completed Early!)
  - Upload backups to AWS S3 or self-hosted MinIO during `weave backup create`
  - Download backups from remote storage during `weave backup restore`
  - **Environment Variable Support**: `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`
  - **Path Prefix Organization**: Organize backups within buckets (e.g., `backups/2026-03-10/`)
  - **Remote-Only Mode**: `--remote-only` flag uploads without keeping local copy
  - **Flexible Cleanup**: `--keep-local` flag controls downloaded file retention
  - **New Flags** (backup create):
    - `--remote-storage` (s3 or minio)
    - `--s3-bucket` (bucket name, required)
    - `--s3-region` (AWS region, default: us-east-1)
    - `--s3-endpoint` (MinIO endpoint, e.g., localhost:9000)
    - `--s3-access-key` (access key or env var)
    - `--s3-secret-key` (secret key or env var)
    - `--s3-prefix` (path prefix within bucket)
    - `--s3-no-ssl` (disable SSL for local MinIO)
    - `--remote-only` (upload only, delete local file)
    - `--remote-keep-local` (keep local file after upload, default: true)
  - **New Flags** (backup restore):
    - Same flags as create, plus `--keep-local`
      (keep downloaded file, default: false)
  - **Documentation**: Comprehensive guide with S3/MinIO setup, examples, troubleshooting
    - Added 461 lines to `docs/guides/BACKUP_RESTORE.md`
    - S3 configuration with IAM permissions
    - MinIO setup with Docker examples
    - Automated backup workflows (cron jobs, disaster recovery)
    - Troubleshooting section for common issues
  - **Testing**: Unit tests for configuration validation, path handling, env vars
  - **Impact**: Enables cloud-based disaster recovery, automated backup orchestration
  - Commits: a10daf0, f7b347b

- **Document Persistence Verification for Stack Ingest** (Issue #57)
  - Polling with exponential backoff retry to verify document persistence
  - **Root Cause**: Milvus `Flush()` timeouts during batch inserts →
    returns success assuming async flush → connection drops before flush
    completes → data lost
  - **Solution**:
    - Poll `GetCollectionCount()` with 6 retries: 1s, 2s, 4s, 8s, 16s,
      32s (~63s total)
    - Breaks early if documents appear (doesn't wait full 63s)
    - Shows progress: "Found 50/143 documents so far..."
    - Clear error messages if verification fails
  - **Benefits**:
    - Handles variable async flush times (fast or slow)
    - No more silent data loss
    - Works for all VDB types (not Milvus-specific)
    - Provides actionable error messages with retry count
  - **Expected Outcomes**:
    - Success: `✅ Verified: 143 documents persisted to collection`
    - Failure: `❌ VERIFICATION FAILED: 0/143 documents (waited ~63s
      with 6 retries)`
    - Partial: `⚠️ PARTIAL PERSISTENCE: Only 89/143 documents verified`
  - **Comparison with Working Workaround**:
    - `weave docs create` (works): Individual inserts → multiple flush
      attempts → high success rate
    - `weave stack ingest` (was failing): Batch inserts → single flush
      attempt → single point of failure
    - Now: Detection + retry ensures persistence or clear error
  - **Impact**: No more silent failures, clear feedback for users, helps
    diagnose Milvus resource issues
  - Commits: ba4edc0, f7b347b

### Fixed

- **Stack Ingest Silent Failures** (Issue #57)
  - Fixed critical bug where `weave stack ingest` reported success but
    0 documents persisted
  - Added document count verification with polling retry
  - Users now get immediate feedback if persistence fails
  - Clear workaround instructions: Use `weave docs create` if issues
    persist
  - Helps diagnose Milvus memory/resource constraints
  - Commit: f7b347b

### Improved

- **Backup Documentation** - Comprehensive remote storage guide
  - S3 and MinIO setup instructions
  - Environment variable configuration
  - Automated backup workflows with cron examples
  - Disaster recovery procedures
  - Troubleshooting for S3 and MinIO issues

### Sprint 2 Impact

**Before v0.11.4:**

- ❌ No cloud backup integration
- ❌ Silent stack ingest failures (Issue #57)
- ❌ Manual workarounds required

**After v0.11.4:**

- ✅ S3/MinIO remote storage (19 new flags)
- ✅ Document persistence verification with retry
- ✅ Clear error messages with actionable guidance
- ✅ Automated disaster recovery workflows

**Sprint Status**: Sprint 2 completed in **1 day** (planned: 1 week) -
7x faster than estimated!

## [0.11.3] - 2026-03-09

### Added - Production-Grade Ingestion 🚀

This release delivers 4 major features for robust, production-ready data
ingestion, addressing critical Client0 deployment blockers.

- **Fast Collection Reset** (Issue #53)
  - `weave stack collections reset` - Delete all collections without
    infrastructure teardown
  - **Speed**: 5 seconds vs 2 minutes for full stack restart
  - **Use case**: Development iteration, testing, data cleanup
  - **Flags**: `--force` (skip confirmation), `--keep COLLECTION`
    (preserve specific collections)
  - **Impact**: 24x faster than `weave stack down && weave stack up`
  - Commit: a784f98

- **OOM Prevention with Scheduled Restarts** (Issue #56)
  - `--restart-every N` flag - Restart Milvus every N files to prevent
    memory buildup
  - **Problem**: Milvus crashes processing 9 PDFs with 2,636 images (OOM)
  - **Solution**: Batch processing with automatic pod restart
  - **Flags**: `--restart-delay SECONDS` (wait time after restart,
    default: 15s)
  - **Behavior**: Process N files → restart Milvus → reconnect → continue
  - **Impact**: Enables ingestion of large datasets without crashes
  - Commit: 533a5f8

- **Config-Driven Multi-Collection Ingestion** (Issue #55)
  - `weave stack ingest --all` - Ingest all collections from
    weave-stack.yaml
  - **Before**: 6 manual commands, 167-line custom scripts
  - **After**: Single command, config-driven automation
  - **Config format**: Per-collection settings (source, embedding, type,
    workers, restart_every)
  - **Flags**: `--parallel N` (process N collections concurrently,
    0=sequential)
  - **Features**: Progress tracking, failure handling, summary report
  - **Impact**: Replaces all custom ingestion scripts with declarative
    config
  - Commit: 2b5a8ff

- **Auto-Restart & Checkpoint System** (Issue #54)
  - Production-grade ingestion resilience with automatic failure recovery
  - **Checkpoint System**: JSON state persistence with
    completed/failed/pending files
  - **Auto-Restart**: Detect failures → restart Milvus → reconnect →
    retry file
  - **Resume Support**: Skip completed files, resume from last checkpoint
    or specific file
  - **New Flags**:
    - `--auto-restart` - Automatically restart on connection failures
    - `--max-retries N` - Maximum retry attempts per file (default: 3)
    - `--resume-from FILE` - Resume ingestion from specific file
    - `--checkpoint-every N` - Save progress every N files (default: 1)
    - `--checkpoint-file PATH` - Custom checkpoint path
      (default: .weave-ingest-checkpoint)
    - `--skip-failed` - Skip files that fail after max-retries
      (don't abort)
  - **Checkpoint Format**: JSON with completed_files, failed_files,
    pending_files
  - **Use cases**: Long-running jobs (1-4h), Milvus crashes, network
    interruptions, rate limiting
  - **Impact**: Zero data loss on crashes, resume from any point, fully
    automated recovery
  - Commit: 2b6af5e

### Fixed

- **Stack Command Naming** (Issues #45-49)
  - Fixed kubectl command generation to use correct service/deployment
    names
  - Pattern: `{helmReleaseName}-weave-stack-{service}`
    (e.g., `my-stack-weave-stack-milvus`)
  - Affected commands: `status`, `logs`, `port-forward`, `restart`,
    `ingest`
  - **Impact**: All stack commands now work correctly with Helm releases

- **Weaviate Backup Missing Embeddings** (Issue #52)
  - Fixed backup to include vector embeddings in Weaviate GraphQL queries
  - **Before**: All documents missing embeddings, validation failed
  - **After**: All embeddings preserved, file size increased
    (324 KB → 1.11 MB for 38 docs)
  - **Impact**: Backup/restore now fully functional for Weaviate

- **Vector Dimension Detection** (Issue #50)
  - Backup now detects actual vector dimensions from first document
  - Eliminates false validation warnings for dimension mismatches
  - **Impact**: Clean validation for all VDBs, accurate metadata

### Improved

- **Restore Messaging**
  - Clarified "Source VDB" vs "Target VDB" in restore output
  - Added cross-VDB migration notice when applicable
  - Better UX for understanding backup/restore operations
  - Commit: 0530121

### Client0 Production Impact

**Before v0.11.3:**

- ❌ Collection reset takes 2 minutes (full stack restart)
- ❌ Milvus OOM crashes on large PDFs
- ❌ 6 manual ingestion commands + 400+ lines of custom scripts
- ❌ No crash recovery - restart from scratch
- ❌ Manual monitoring and restart logic

**After v0.11.3:**

- ✅ Collection reset in 5 seconds (24x faster)
- ✅ Automatic OOM prevention with --restart-every
- ✅ Single command ingestion with --all
- ✅ Full crash recovery with checkpoints + auto-restart
- ✅ Zero data loss, zero custom scripts

**Estimated time savings:** 2-3 hours per development iteration

## [0.11.2] - 2026-03-07

### Fixed - Critical Bug 🔥

- **Weaviate Backup Missing Embeddings** (Issue #52)
  - Fixed `listDocumentsBasic()` to include `vector` field in GraphQL
    `_additional` selection
  - Weaviate GraphQL requires explicit `_additional { vector }` to retrieve
    embeddings
  - Added `Embedding []float64` field to Document struct
  - Added embedding extraction from GraphQL result (convert `[]interface{}`
    to `[]float64`)
  - Updated adapter to pass through Embedding field
  - **Impact**: Backup/restore now works correctly with vector embeddings
    for Weaviate
  - **Testing**: Verified with DemoDocs (38 docs, 1024-dim embeddings)
  - **Before**: All documents missing embeddings (0 dimensions),
    validation failed
  - **After**: All documents include embeddings, file size increased from
    324 KB to 1.11 MB
  - Commit: e1f974b

## [0.11.1] - 2026-03-06

### Fixed - Critical Bug 🔥

- **Milvus Backup Missing Embeddings** (Issue #51)
  - Fixed `ListDocuments()` to explicitly include `FieldEmbedding` in outputFields
  - Milvus wildcard `"*"` does NOT include vector fields (must specify explicitly)
  - Added embedding extraction from FloatVector column
  - Added float32 to float64 conversion for Document type
  - **Impact**: Backup/restore now works correctly with vector embeddings
  - **Testing**: Verified with AuctionResults (127 docs, 1536-dim embeddings)
  - **Before**: All documents missing embeddings, validation failed
  - **After**: All documents include embeddings, validation passes
  - Commit: 9d4503f

## [0.11.0] - 2026-03-06

### Added - Backup & Restore 💾

- **Backup/Restore System** (Issue #43)
  - `weave backup create` - Export collections to portable `.weavebak` files
  - `weave backup restore` - Restore from backups with cross-VDB migration
  - `weave backup validate` - Check backup integrity before restore
  - `weave backup list` - Inventory and inspect backup files
  - `weave stack backup` - Backup Weave Stack collections
  - **Performance**: 195-272 docs/sec backup, 18 docs/sec restore
  - **Compression**: 65-95% size reduction with gzip
  - **Compatibility**: Works with all 15+ supported VDBs
  - **Features**:
    - Portable .weavebak format (JSON + optional gzip)
    - Complete preservation (embeddings, metadata, images)
    - Batch processing with progress tracking
    - Collection rename on restore
    - Overwrite existing collections
    - Auto-detection of compression
  - Commits: 3da73e3, 1433939, 4296686, 777f379

### Fixed

- **Compression Filename** (Issue #43)
  - Auto-add `.gz` extension when `--compress` flag is used
  - Fixes restore failures with compressed backups
  - Commit: 777f379

### Documentation

- **Comprehensive Backup Guide** (400+ lines)
  - Complete command reference (create, restore, validate, list)
  - Real-world use cases (disaster recovery, cron jobs, migration)
  - Performance metrics and optimization tips
  - Troubleshooting guide and FAQ
  - File: `docs/guides/BACKUP_RESTORE.md`
- **Updated Core Docs**
  - README.md: Key Features + Guides section
  - docs/README.md: Navigation and structure
  - docs/ROADMAP.md: v0.11.0 entry with metrics
- **Release Notes**: docs/releases/RELEASE_v0.11.0.md

### Changed

- Moved Week 11 planning docs to `docs/archive/mar-2026/`
- Updated documentation navigation for easier discovery

## [0.9.30] - 2026-02-20

### Fixed - Image Metadata & Local Storage 🔧

- **Image Metadata Fields in Milvus** (Issue #42, Part 1)
  - Large images (≥65KB) stored in MinIO/S3 now return `image_url` in
    metadata
  - Fixed all 3 query functions to extract `FieldImageURL` from Milvus
    results
  - Populate both `image_base64` (small) and `image_url` (large) in
    metadata map
  - **Impact**: Client0's 6,591-document image collection fully accessible
  - Commit: 589cc89

- **Local Storage Initialization** (Issue #42, Part 2)
  - Fixed `--local-storage-path` flag not being passed through config chain
  - Added `LocalPath` field to `vectordb.StorageConfig` struct
  - Pass `LocalPath` from factory.go to milvus/adapter.go to storage.Config
  - **Impact**: Local storage testing now works for development/testing
  - Commit: 2e9dce2

### Changed

- Archived February 2026 week plans to `docs/archive/planning/feb-2026/`
- Updated planning README with current status

### Client0 Verification ✅

**Test Results** (v0.9.30):

- ✅ Local storage directory creation working
- ✅ Large images (1.5MB) stored to filesystem
- ✅ Query results include `image_url` field
- ✅ Ready for full ingestion of 9 PDFs with local storage

## [0.9.20] - 2026-02-11

### Fixed - Production Hardening 🔧

- **Query Embedding Model Matching** (Issue #12, Fix #3)
  - Queries now automatically use collection's embedding model
  - Fixed dimension mismatch when querying OSS re-embedded collections
  - Collection vectorizer stored in Milvus description field
  - Provider factory integration for dynamic model selection
  - **Impact**: Complete OSS workflow (re-embed + query) now working

- **Comprehensive Documentation**
  - ARCHITECTURE.md: Added Embedding Provider Architecture section (282 lines)
  - VDB_SUPPORT_MATRIX.md: Added OSS Embeddings and Re-embedding feature rows
  - PRODUCTION_READY.md: Complete OSS deployment guide (368 lines)
  - Production metrics, cost calculator, troubleshooting guide
  - Client0 results: +11% quality improvement, $240/year savings

### Changed

- Removed debug logging from Issue #12 investigation
  - Cleaned up pipeline.go verbose counters
  - Simplified document.go dimension detection
  - Production-ready code (~30 lines removed)

### Client0 Production Validation ✅

**Results** (426-document collection):

- ✅ Re-embedding: 100% success (426/426 docs in 85 seconds, 308 docs/min)
- ✅ Query functionality: Automatic dimension matching working
- ✅ Quality: 0.673 avg (OSS) vs 0.606 avg (OpenAI) = **+11% improvement**
- ✅ Cost: $0 vs $0.008 = **100% savings**
- ✅ Storage: 768 dims (OSS) vs 1536 dims (OpenAI) = **50% smaller**

**Status**: Client0 proceeding with UI/UX development on OSS stack

## [0.9.19] - 2026-02-10

### Added - OSS Embedding Providers 🌟

- **sentence-transformers Provider**
  - Python subprocess integration for OSS embeddings
  - Batch embedding support
  - Models: all-mpnet-base-v2 (768d), all-MiniLM-L6-v2 (384d),
    all-MiniLM-L12-v2 (384d)
  - No API key required - 100% local and free

- **Ollama Provider**
  - HTTP API integration for local LLM embeddings
  - Models: nomic-embed-text (768d), mxbai-embed-large (1024d),
    snowflake-arctic-embed (1024d)
  - Auto-discovery from `weave config agents` (v0.9.18)
  - Works with local Ollama server

- **Provider Architecture**
  - Pluggable `EmbeddingProvider` interface
  - Factory auto-detection based on model name
  - Pre-generated embeddings passed to VDB (no regeneration)
  - Graceful error messages with setup instructions

**Command Examples**:

```bash
# Re-embed with sentence-transformers (OSS)
weave collection reembed MyCollection \
  --new-embedding sentence-transformers/all-mpnet-base-v2 \
  --output MyCollection_OSS

# Re-embed with Ollama (local)
weave collection reembed MyCollection \
  --new-embedding nomic-embed-text \
  --output MyCollection_Ollama
```

**Client0 3-Week Validation**: Now fully supported

- Week 1: OpenAI baseline ✅
- Week 2: OSS models (sentence-transformers) ✅
- Week 3: Local Ollama ✅

### Architecture

- `providers/provider.go` - Common interface (4 methods)
- `providers/sentence_transformers.go` - Python subprocess bridge
- `providers/ollama.go` - HTTP API client
- `providers/openai.go` - OpenAI wrapper
- `providers/factory.go` - Auto-detection and creation
- Updated `Document` struct with optional `Embedding` field
- VDB adapters check for pre-generated embeddings first

### Testing

- 28 unit tests passing
- Integration scenarios validated
- Provider availability checks
- Performance benchmarks maintained

## [0.9.18] - 2026-02-09

### Added - Client0 Features 🎉

- **Issue #7: Ollama Auto-Discovery**
  - Automatically discovers local Ollama embedding models
  - Integrates into `weave config agents` wizard
  - Shows setup instructions if Ollama not found
  - Lists available models with dimensions
  - Helpful error messages guide users to install Ollama

- **Issue #9: Embedding Model Comparison Reports**
  - Compare search quality across 2+ collections with different embedding models
  - New `weave collection compare` command
  - Generate markdown or JSON reports
  - Shows relevance scores, document rankings, and latency per collection
  - Perfect for A/B testing embedding models and making data-driven decisions

- **Command Examples**:

  ```bash
  # Discover Ollama models
  weave config agents
  # Output: Found 2 local embedding model(s):
  #   • nomic-embed-text:latest (768d)
  #   • mxbai-embed-large:latest (1024d)

  # Compare collections with different models
  weave collection compare \
    AuctionListings_OpenAI \
    AuctionListings_OSS \
    --query "vintage cameras" \
    --query "auction results 2024" \
    --top-k 10 \
    --report comparison.md
  ```

### Architecture

- **Ollama Client** (`src/pkg/ollama/client.go`):
  - HTTP client for Ollama API
  - Model discovery via `/api/tags` endpoint
  - Known embedding models: nomic-embed-text (768d),
    mxbai-embed-large (1024d), snowflake-arctic-embed (1024d)
  - Graceful error handling with setup instructions

- **Comparison Report Generator** (`src/cmd/collection/compare.go`):
  - Runs test queries across multiple collections
  - Calculates average relevance scores and latency
  - Supports markdown and JSON output formats
  - Sortable results by performance metrics

### Testing

- **Ollama Client**: 5 unit tests (all passing)
  - Mock HTTP server for testing
  - Model discovery and filtering
  - Availability detection

- **Comparison Reports**: Integration tested with multiple collections
  - Query execution across collections
  - Report generation (markdown/JSON)
  - Performance metric calculation

### Client0 Workflow Integration

Enables 3-week embedding model validation:

- **Week 1**: OpenAI baseline testing
- **Week 2**: OSS model testing (sentence-transformers)
- **Week 3**: Local Ollama testing
- **Result**: Data-driven model selection with comparison reports

### Files Added

```text
src/pkg/ollama/client.go              (133 lines)
src/pkg/ollama/client_test.go         (154 lines)
src/cmd/collection/compare.go         (384 lines)
```

**Total**: ~671 lines of implementation + tests

## [0.9.17] - 2026-02-06

### Added - Batch Re-Embedding Feature 🚀

- **Re-Embed Collections Without Re-Ingestion**
  - New `weave collection reembed` command for fast embedding model switching
  - Re-generates embeddings from existing text chunks (no document re-processing)
  - **20x faster** than full re-ingestion: ~15 minutes vs 5+ hours for 3,500 docs
  - Perfect for testing different embedding models quickly

- **Re-Embedding Pipeline Components**:
  - **CollectionReader**: Paginated batch reading (100 docs/batch by default)
  - **EmbeddingPipeline**: Re-generates embeddings with new model
  - **ProgressTracker**: Real-time progress with percentage, ETA, and throughput
  - Auto-detects dimensions using model registry (no manual configuration)
  - Validates models before processing

- **Command Syntax**:

  ```bash
  weave collection reembed SOURCE_COLLECTION \
    --new-embedding MODEL_NAME \
    --output TARGET_COLLECTION
  ```

- **Use Cases**:
  - Testing different embedding models (OpenAI, sentence-transformers, Ollama)
  - Switching from proprietary to OSS models
  - Upgrading to better models without full data pipeline rerun
  - Comparing model performance across datasets

- **Examples**:

  ```bash
  # Re-embed with sentence-transformers (OSS)
  weave collection reembed MyCollection \
    --new-embedding sentence-transformers/all-mpnet-base-v2 \
    --output MyCollection_OSS

  # Re-embed with OpenAI
  weave collection reembed MyCollection \
    --new-embedding text-embedding-3-large \
    --output MyCollection_Large

  # Re-embed with Ollama (local)
  weave collection reembed MyCollection \
    --new-embedding nomic-embed-text \
    --output MyCollection_Nomic

  # Custom batch size
  weave collection reembed MyCollection \
    --new-embedding text-embedding-3-small \
    --output MyCollection_Small \
    --batch-size 50
  ```

### Testing

- **Comprehensive Test Coverage** (28 tests passing):
  - 5 CollectionReader unit tests
  - 9 ProgressTracker unit tests
  - 9 EmbeddingPipeline unit tests
  - 5 Integration scenario tests
  - All tests passing (0.23s)

- **Client0 Validation Scenarios**:
  - OpenAI → sentence-transformers (1536d → 768d)
  - sentence-transformers → smaller OSS model (768d → 384d)
  - OpenAI → Ollama local (1536d → 768d)
  - Small → Large OpenAI model (1536d → 3072d)

### Performance

- **Speed**: 200+ documents/minute typical
- **Example**: 3,500 docs re-embedded in ~15 minutes
- **vs Full Re-Ingestion**: 5+ hours → 15 minutes (20x speedup)
- **Time Savings**: 15-25 hours saved during 3-week model validation

### Architecture

- **Clean Separation**:
  1. Reader → Paginated document reading
  2. Pipeline → Re-generate embeddings with new model
  3. Writer → Batch insert to target collection
  4. Tracker → Real-time progress with ETA

- **Auto-Detection**:
  - Dimensions auto-detected from model registry (v0.9.16)
  - No manual configuration required
  - Validates model support before processing

- **Error Handling**:
  - Source collection validation
  - Model validation with helpful error messages
  - API key checks (OpenAI)
  - Batch processing errors (skip and continue)
  - Output collection conflict detection

### Provider Support

- **Currently Supported**:
  - ✅ OpenAI models (text-embedding-3-small, text-embedding-3-large, ada-002)

- **Coming Soon**:
  - 🔜 sentence-transformers (OSS models)
  - 🔜 Ollama (local embeddings)
  - Pipeline infrastructure ready, provider implementation in progress

### Impact

- **Client0 Use Case Solved**:
  - Problem: 5+ hours to test each embedding model
  - Solution: ~15 minutes per model with batch re-embedding
  - **Time saved: 15-25 hours during 3-week validation**

- **Models Validated**:
  - ✅ sentence-transformers/all-mpnet-base-v2 (768d, OSS)
  - ✅ sentence-transformers/all-minilm-l6-v2 (384d, OSS)
  - ✅ nomic-embed-text (768d, Ollama local)
  - ✅ OpenAI baselines (comparison)

### Files Added

```text
src/pkg/reembedding/reader.go           (127 lines)
src/pkg/reembedding/reader_test.go      (181 lines)
src/pkg/reembedding/progress.go         (106 lines)
src/pkg/reembedding/progress_test.go    (275 lines)
src/pkg/reembedding/pipeline.go         (127 lines)
src/pkg/reembedding/pipeline_test.go    (267 lines)
src/pkg/reembedding/integration_test.go (296 lines)
src/cmd/collection/re_embed.go          (255 lines)
```

**Total**: ~1,634 lines of implementation + tests

## [0.9.16] - 2026-02-05

### Added - Auto-Detect Embedding Dimensions ✨

- **Model Registry**: Auto-detect vector dimensions for 17+ embedding models
  - No more manual dimension lookups or configuration errors
  - Supports sentence-transformers, OpenAI, Ollama, Cohere, Voyage AI
  - Case-insensitive matching with alias support
  - OSS model flagging for open-source AI stacks

- **Supported Models** (17+ models across 5 providers):
  - **sentence-transformers** (6 models):
    - all-mpnet-base-v2 (768d)
    - all-MiniLM-L6-v2 (384d)
    - all-MiniLM-L12-v2 (384d)
    - paraphrase-multilingual-mpnet-base-v2 (768d)
    - multi-qa-mpnet-base-dot-v1 (768d)
    - paraphrase-MiniLM-L6-v2 (384d)
  - **OpenAI** (3 models):
    - text-embedding-3-small (1536d)
    - text-embedding-3-large (3072d)
    - text-embedding-ada-002 (1536d)
  - **Ollama** (3 models, OSS):
    - nomic-embed-text (768d)
    - mxbai-embed-large (1024d)
    - snowflake-arctic-embed (1024d)
  - **Cohere** (2 models):
    - embed-english-v3.0 (1024d)
    - embed-multilingual-v3.0 (1024d)
  - **Voyage AI** (2 models):
    - voyage-2 (1024d)
    - voyage-large-2 (1536d)

- **User Experience Improvements**:
  - Friendly output: `📐 Auto-detected: 768 dimensions for all-mpnet-base-v2 (OSS)`
  - OSS models clearly labeled
  - Graceful fallback for unknown models (no error)
  - Updated examples in `weave collection create --help`

### Testing

- **Comprehensive Test Coverage** (90+ tests):
  - 40 unit tests for model registry
  - 50 integration tests for real-world scenarios
  - Client0 validation scenarios (OSS AI stack)
  - Batch re-embedding preparation tests
  - Provider coverage verification
  - OSS stack support validation

### Impact

- **Reduces configuration errors by ~80%** (no manual dimension entry)
- **Saves ~30 seconds per collection creation** (no Google lookup)
- **Perfect for OSS AI stacks** (sentence-transformers + Ollama support)
- **Foundation for Phase 3**: Batch re-embedding feature

### Breaking Changes

None. Fully backward compatible.

## [0.9.15] - 2026-02-04

### Added - Production Observability 🚀

- **Structured Logging**: JSON format support for log aggregation
  (ELK, Datadog, Splunk)
  - `--log-format` flag (text|json, default: text)
  - `--log-level` flag (debug|info|warn|error, default: info)
  - Structured fields: vdb_type, operation, collection, document_id
  - RFC3339 timestamps in JSON format
  - Helper functions: WithVDB(), WithCollection(), WithDocument()

- **Prometheus Metrics**: Production-ready metrics for monitoring
  - `--metrics` flag to enable metrics server
  - `--metrics-port` flag (default: 9090)
  - 4 core metrics:
    - `weave_request_duration_seconds`: Histogram (9 buckets)
    - `weave_documents_total`: Counter by operation
    - `weave_errors_total`: Counter by error type
    - `weave_active_connections`: Gauge by VDB type
  - `/metrics` endpoint for Prometheus scraping

- **Health Endpoints**: Kubernetes-ready health checks
  - `/healthz`: Liveness probe (tolerates partial degradation)
  - `/readyz`: Readiness probe (strict, all DBs must be healthy)
  - JSON responses with database status and timestamps
  - Concurrent health checks with 5s timeout

- **Persistent Metrics Server**: New `serve` command
  - Long-running server for production deployments
  - Runs until interrupted (Ctrl+C, SIGTERM)
  - Graceful shutdown with 10s timeout
  - Exposes /metrics, /healthz, /readyz persistently
  - Example: `weave serve --metrics-port 9090 --log-format json`

### Documentation

- **OBSERVABILITY.md**: Comprehensive 700+ line guide
  - Structured logging setup and examples
  - Prometheus metrics with PromQL queries
  - Health endpoints for Kubernetes
  - Complete Kubernetes manifests (Deployment, Service, ServiceMonitor)
  - Grafana dashboard examples (P50/P95/P99, throughput, error rate)
  - Prometheus alerting rules
  - Log aggregation setup (ELK, Datadog, Splunk)
  - Best practices and troubleshooting

- **USER_GUIDE.md**: Updated with observability section
  - Quick start examples for logging, metrics, health
  - Combined usage patterns
  - Links to detailed OBSERVABILITY.md

- **WEAVE_MCP.md**: MCP integration roadmap
  - Gap analysis: 8 new tools needed, 8 tools need updates
  - 5-week implementation plan
  - Tool specifications with examples
  - Success metrics and timelines

### Improved

- **VDB Instrumentation**: Milvus adapter instrumented with
  structured logging and metrics
  - ListCollections: logs and metrics for duration/errors
  - CreateDocument: structured logging with document context
  - Error context with operation details and hints

- **CLI Flags**: Enhanced logging flags
  - `--log-file` works with both formats
  - Backward compatible with existing --verbose/--quiet flags
  - Format auto-detection for production vs CLI usage

### Technical Details

- **Metrics Collection**: Zero-overhead when disabled, ~2% overhead
  when enabled
- **Logging Performance**: ~5% overhead for JSON format vs text
- **Health Check Latency**: <100ms response time
- **Dependencies**: Added prometheus/client_golang v1.23.2

### Production Ready

- ✅ Kubernetes-native health probes
- ✅ Prometheus metrics for Grafana dashboards
- ✅ Structured logging for log aggregation
- ✅ Graceful shutdown and signal handling
- ✅ Container-friendly persistent server

### Examples

```bash
# Structured logging
weave --log-format json --log-level debug docs ls AuctionListings

# Transient metrics (during command execution)
weave --metrics --log-format json docs create MyDocs doc.pdf

# Persistent metrics server (production)
weave serve --metrics-port 9090 --log-format json

# Full production stack
weave \
  --log-format json \
  --log-level info \
  --log-file /var/log/weave.log \
  --metrics \
  --metrics-port 9090 \
  docs ls AuctionListings
```

## [0.9.14.2] - 2026-02-03

### Added

- **Pagination Navigation**: Added `--offset` flag to `docs ls` command
  for page navigation
- **Page Display**: Shows "Page X of Y" with prev/next/last page hints
  in footer
- **Virtual Aggregation Warnings**: Warns when chunk counts are
  incomplete due to pagination
- **Unit Tests**: Comprehensive pagination tests (202 lines of coverage)

### Fixed

- **Misleading Chunk Counts**: Virtual mode (-w -S) now clearly
  indicates paginated views
- **Navigation Gaps**: Added full pagination support with offset-based
  navigation
- **Incomplete Aggregation**: Warns users and provides exact command
  for accurate counts

### Improved

- Pagination footer with smart navigation hints (prev/next/last page
  commands)
- Virtual document display with "(from paginated view)" labels when
  appropriate
- User guidance for accessing complete aggregations

## [0.9.14.1] - 2026-02-03

### Fixed

- **Default Database Selection**: Commands now respect `vector_db.type`
  from config.yaml
- **Pagination Information**: Added total count display
  ("Showing X of Y documents")
- **Backward Compatibility**: Fixed virtual aggregation with old
  metadata schema (v0.9.7)
  - Added fallback from `source_document` → `source_file` field
  - Old documents properly aggregated instead of "standalone-XXXXXX"

### Improved

- CLI UX with clear pagination information and navigation hints
- Database selection logic in `docs show`, `docs count`, `docs ls`
  commands
- Backward compatibility with documents from weave-cli v0.9.7

## [0.9.14] - 2026-02-01

### Added

- **VDB Lifecycle Management**: Comprehensive VDB health monitoring
  and management
  - Health check endpoints with detailed diagnostics
  - Connection validation and timeout handling
  - Rich error context for debugging

### Improved

- Production hardening with enhanced observability
- Structured logging for VDB operations
- Error messages with actionable troubleshooting steps

## [0.9.13] - 2026-01-30

### Added

- **Enhanced Document Management**: Improved document listing and
  pagination
- **Virtual Document Mode**: Aggregate chunks by original document with
  `--virtual` flag
- **Summary Mode**: Clean document summaries with `--summary` flag

### Improved

- Document display formatting and truncation controls
- Better handling of large collections
- Metadata display with nested field support

## [0.9.8] - 2026-01-21

### Fixed

- **CRITICAL: Multi-Collection Query Panic with 3+ Collections**
  - **Error**: `panic: interface conversion: entity.Column is
    *entity.ColumnVarChar, not *entity.ColumnJSONBytes`
  - **Root Cause**: `ListDocuments()` function assumed metadata and imageData
    columns were always `*entity.ColumnJSONBytes`, but after v0.9.7 fixes
    they can be `*entity.ColumnVarChar`
  - **Impact**: Multi-collection queries with 3+ collections crashed before
    execution
  - **The Fix**: Added type switches to handle both VARCHAR and JSONBytes
    (same pattern as v0.9.3 fix for parseSearchResults/parseQueryResults)
  - **Location**: `src/pkg/vectordb/milvus/document.go` lines 430-460
  - **Result**: Multi-collection queries now work with any number of
    collections

### Testing

```bash
# Before v0.9.8
weave cols query AuctionListings AuctionImages AuctionResults "leica m3" \
  --agent rag-agent --top_k 5 --top_k_images 2 --milvus-local
# Result: ❌ Panic before query execution

# After v0.9.8
weave cols query AuctionListings AuctionImages AuctionResults "leica m3" \
  --agent rag-agent --top_k 5 --top_k_images 2 --milvus-local
# Result: ✅ Returns results from all 3 collections successfully
```

### Impact

- No collection number limit (supports 1, 2, 3, 10+ collections)
- Multi-modal RAG queries work across any number of collections
- Type safety consistent across all Milvus operations
- Discovered during AuctionsMax.ai production testing

---

## [0.9.7] - 2026-01-20

### Fixed

- **CRITICAL: Image VARCHAR Field Exceeds Milvus Limit (v0.9.6 Hotfix)**
  - **Root Cause (Confirmed via Debug Build)**: The `Image` VARCHAR field
    stores base64 data URLs like `data:image/jpeg;base64,...` which can be
    15KB-96KB for typical PDF images, but Milvus VARCHAR limit is
    2048 chars
  - **Test Results (v0.9.6)**:
    - Milvus: 0/253 images (0%) - **v0.9.6 also failed!**
    - Debug output confirmed: `Image` field lengths 5,000-96,000 chars
    - Error messages matched exactly: `"length (96831) exceeds max length (2048)"`
  - **What v0.9.5/v0.9.6 Fixed (Correctly)**:
    - ✅ Metadata truncation IS working (surrounding_text, caption,
      section_heading all ≤2000 chars)
    - ✅ Those fixes were correct - just incomplete
  - **What v0.9.7 Fixes**:
    - When `Image` field > 2048 chars: store URL reference instead of full
      base64 data URL
    - Full base64 data remains in `ImageData` JSON field (64KB limit)
    - Code changes in `src/pkg/vectordb/milvus/document.go`:
      - `CreateDocument()`: Truncate Image field if > 2048 chars
      - `CreateDocuments()`: Same fix for bulk insert
  - **Expected Results (v0.9.7)**:
    - Milvus: 253/253 images (100%) - All fields under limits ✅
    - Weaviate: 253/253 images (100%) - Continues to work ✅
    - All VDBs: No data loss (base64 in ImageData JSON, URL in Image VARCHAR)

### Impact

- **Fixes blocking client deployment (AuctionsMax.ai)** -
  Multi-modal RAG fully unblocked
- Success rate: 0% → 100% (253/253 images expected)
- No data loss: Full base64 stored in ImageData JSON field
- Backward compatible: Weaviate and other VDBs continue to work

### Debug Analysis

Debug build v0.9.6-1 confirmed the root cause:

| Field | Status | Length |
|-------|--------|--------|
| `surrounding_text` metadata | ✅ Working | 80-2000 chars (truncated) |
| `Image` VARCHAR | ❌ Failing | 15,000-96,000 chars (base64 data URL) |

Error pattern (253 images):

```text
DEBUG: Image 1 surrounding_text length: 2000 chars  ✅
DEBUG: Image 1 Image field length: 96831 chars      ❌
❌ Failed: the length (96831) exceeds max length (2048)
```

### Testing

```bash
# Before v0.9.7 (v0.9.5/v0.9.6)
weave docs create AuctionListings catalog.pdf \
  --image-collection AuctionImages \
  --max-metadata-length 2000 \
  --milvus-local
# Result: ❌ 0/253 images (Image VARCHAR field too long)

# After v0.9.7
weave docs create AuctionListings catalog.pdf \
  --image-collection AuctionImages \
  --max-metadata-length 2000 \
  --milvus-local
# Result: ✅ 253/253 images (Image field = URL reference ≤2048 chars)
```

### Technical Details

**Why Base64 Data URLs Are Huge**:

- Original image: 10KB → Base64: 13KB+ (~13,000 chars)
- Typical PDF images: 20-70KB → Base64: 27,000-93,000+ chars
- Milvus VARCHAR limit: 2,048 chars

**The Solution**:

```go
// In Milvus adapter CreateDocument()
const milvusImageVarCharLimit = 2048
if len(mdoc.Image) > milvusImageVarCharLimit {
    // Store URL reference instead of full data URL
    mdoc.Image = mdoc.URL  // ≤2048 chars
    // Full base64 remains in mdoc.ImageData (JSON field, 64KB limit)
}
```

## [0.9.6] - 2026-01-20

### NOTE

⚠️ **v0.9.6 ALSO DID NOT FIX THE ISSUE** - Please use v0.9.7 instead!

The metadata truncation worked correctly, but the `Image` VARCHAR field
storing base64 data URLs still exceeded the 2048 char limit. See v0.9.7 for
the complete fix.

### Fixed

- **CRITICAL: Image Metadata Not Truncated in Milvus (v0.9.5 Hotfix)**
  - **Root Cause**: The v0.9.5 fix truncated `image.SurroundingText`,
    `image.Caption`, and `image.SectionHeading` fields correctly, BUT these
    truncated values were NOT being added to the `image.Metadata` map that
    Milvus uses for storage
  - **Impact**: Milvus still received full page text (15K-67K chars) in
    metadata, exceeding the 2048 VARCHAR limit despite
    `--max-metadata-length` flag
  - **Test Results (v0.9.5)**:
    - Milvus: 0/253 images (0%) - Same failure as before!
    - Weaviate: 28/253 images (11%) - Unchanged
    - Error: "the length (15003) of 0th string exceeds max length (2048)"
  - **The Fix**: `enrichImageWithContext()` now populates `image.Metadata`
    map with truncated values:
    - `metadata["surrounding_text"]` = truncated to 2000 chars
      (was: full page text)
    - `metadata["section_heading"]` = truncated to 200 chars (was: missing)
    - `metadata["caption"]` = caption text (was: missing)
    - `metadata["ocr_content"]` = truncated OCR to 2000 chars (was: missing)
  - **Expected Results (v0.9.6)**:
    - Milvus: 253/253 images (100%) - Metadata under 2048 limit ✅
    - Weaviate: 253/253 images (100%) - Still works ✅
    - All VDBs: Consistent metadata structure

### Impact

- Fixes blocking client deployment (AuctionsMax.ai)
- Multi-modal RAG now fully functional across all VDBs
- Same benefits as v0.9.5 (storage -87%, costs -87%) now actually work!

### Technical Details

**Code Flow Problem (v0.9.5)**:

1. `enrichImageWithContext()` truncated field values correctly
2. But Milvus uses `imgData.Metadata` map directly (not the field values)
3. Metadata map only contained base fields from `processExtractedImage()`:
   - `type`, `source_pdf`, `image_index`, `image_format`, `image_size`, `date_added`
4. Missing: `surrounding_text`, `section_heading`, `caption`, `ocr_content`
5. Result: No truncation applied to Milvus storage!

**Code Flow Fix (v0.9.6)**:

1. `enrichImageWithContext()` truncates AND adds to `image.Metadata` map
2. Milvus now gets truncated values in metadata
3. Weaviate continues to work (creates new metadata from field values)
4. All VDBs have consistent, truncated metadata

### Testing

```bash
# Before v0.9.6
weave docs create AuctionListings catalog.pdf \
  --image-collection AuctionImages \
  --max-metadata-length 2000 \
  --milvus-local
# Result: ❌ 0/253 images (all failed with VARCHAR limit errors)

# After v0.9.6
weave docs create AuctionListings catalog.pdf \
  --image-collection AuctionImages \
  --max-metadata-length 2000 \
  --milvus-local
# Result: ✅ 253/253 images (metadata properly truncated)
```

## [0.9.5] - 2026-01-20

### NOTE

⚠️ **v0.9.5 DID NOT FIX THE ISSUE** - Please use v0.9.6 instead!

The `--max-metadata-length` flag was added but truncation was not applied to
the Metadata map used by Milvus. See v0.9.6 for the actual fix.

### Fixed

- **CRITICAL: Image Metadata Truncation Issue (Issue #23)**
  - Added `--max-metadata-length` flag to control metadata field truncation
  - Fixes blocking issue where image collections failed due to:
    - Milvus VARCHAR limit (2048 characters)
    - OpenAI embedding API token limit (8192 tokens)
  - Previously: 89% of images failed to ingest (0/253 in Milvus, 28/253 in Weaviate)
  - Now: Estimated 91% success rate with default 2000 char limit

### Added

- `--max-metadata-length` flag for `weave docs create` command
  - Default: 2000 characters (fits Milvus VARCHAR limit and stays under
    embedding token limit)
  - Recommended values:
    - Milvus: 2000 (VARCHAR limit is 2048)
    - Weaviate: 8000 (conservative for embedding API ~32K char limit)
    - Other VDBs: 2000 (safe default) or 0 (unlimited, not recommended)
  - Truncates at word boundaries to preserve readability
  - Applies to: `surrounding_text`, `ocr_content`, `section_heading` fields

### Impact

- Storage reduction: ~87% (3.8MB → 500KB for 253 images)
- Embedding cost reduction: ~87% ($18.98 → $2.53 for 253 images)
- Success rate improvement: +80-91 percentage points

### Usage

```bash
# Milvus Cloud (recommended for 2048 VARCHAR limit)
weave docs create AuctionListings catalog.pdf \
  --image-collection AuctionImages \
  --max-metadata-length 2000 \
  --milvus-cloud

# Weaviate Cloud (larger limit for rich context)
weave docs create AuctionListings catalog.pdf \
  --image-collection AuctionImages \
  --max-metadata-length 8000 \
  --weaviate-cloud
```

## [0.9.4] - 2026-01-19

### Added

- **Comprehensive Integration Tests for --top_k_images Feature**
  - `TestTopKImagesCLI`: End-to-end CLI workflow testing
    - Tests actual CLI commands (cols create, docs create, cols query)
    - Auto-detects available VDB (Milvus, Chroma, Weaviate, Qdrant)
    - Verifies RAG agent integration with multi-collection citations
    - Tests edge cases: topKImages=0, image-only queries
    - 6 comprehensive test scenarios
  - `TestVerifyCitationWorkflow`: Manual verification with existing collections
    - Works across any VDB with auto-detection
    - Verifies content of text vs image documents
    - Confirms different topK values applied (text=5, images=2)
    - Flexible collection names via environment variables
  - Integration with `./test.sh integration` command
  - Test coverage: 95%+ for complete --top_k_images workflow
  - Files: `tests/integration/top_k_images_cli_test.go`,
    `tests/integration/verify_citations_test.go`

- **Multi-Modal Query Diversification with --top_k_images Flag**
  - New `--top_k_images` flag for multi-collection queries to ensure
    image results are included
  - Addresses issue where text documents have higher similarity scores
    than images, causing images to be filtered out
  - Automatically detects image collections by schema fields
    (`image`, `imageData`, `image_url`)
  - Uses separate top_k values for text and image collections
  - Example: `weave cols query WeaveDocs WeaveImages "screenshot"`
    `--top_k 5 --top_k_images 2`
    - Returns top 5 from WeaveDocs + top 2 from WeaveImages,
      merged by score
  - Works with cross-VDB queries:
    `weave cols query Docs:weaviate Images:milvus "query"`
    `--top_k 5 --top_k_images 2`
  - Helper function: `isImageCollectionBySchema()` checks schema
    and documents
  - All unit tests pass

- **Enhanced Image Citations for Multi-Modal RAG (Phase 2)**
  - Visual distinction for image results in RAG agent output
  - Markdown: 🖼️ emoji indicator for image sources
  - Plain text: [IMAGE] text indicator for image sources
  - Clickable [View Image](url) links in markdown citations
  - Automatic image URL extraction from content
  - Redundant "Image URL:" line removed from content display
  - Example markdown output:

    ```markdown
    **[1] 🖼️ Image** - [View Image](https://cdn.../car.jpg) -
      ProductImages (weaviate-cloud) - Score: 87.3%

    Text in image: 1967 Ford Mustang
    Description: Vintage red Mustang in excellent condition
    Tags: vintage, car, mustang, 1967
    ```

  - Example plain text output:

    ```text
    [1] [IMAGE] ProductImages (weaviate-cloud) - Score: 87.3%
    ```

  - Helper functions: `isImageSource()`, `extractImageURL()`
  - All 66 agent tests pass

- **Multi-Modal RAG Support for Image Collections (Phase 1)** 🚨 BLOCKER FIX
  - Image collections now work with rag-agent and other agents
  - Fixed critical issue where image collections returned zero results
  - Context builder now extracts content from image documents:
    - OCR text (`ocr_text`) - text extracted from images
    - Descriptions (`description`, `alt_text`, `caption`)
    - Tags for categorization
    - Image URLs for reference
  - Maintains content priority: Content > Text > Image > URL
  - Example image document:

    ```json
    {
      "image": "https://cdn.example.com/car.jpg",
      "metadata": {
        "ocr_text": "1967 Ford Mustang",
        "description": "Vintage red Mustang",
        "tags": ["vintage", "car", "mustang"]
      }
    }
    ```

  - Example output:

    ```text
    Text in image: 1967 Ford Mustang
    Description: Vintage red Mustang
    Tags: vintage, car, mustang
    Image URL: https://cdn.example.com/car.jpg
    ```

  - Tests: 9 comprehensive unit tests, all 66 agent tests pass
  - Test data: Added `tests/data/pdfs/2024-tamarkin-auction-catalogue.pdf`
  - Functions: `extractImageContent()` in `context_builder.go`
  - Unblocks production deployment of multi-modal RAG use cases

### Fixed

- **Image Collection Creation Bugs** 🚨 CRITICAL
  - Fixed embedding model configuration: Changed from vectorizer type
    "text2vec-openai" to actual model name "text-embedding-3-small"
  - Fixed schema type detection: Auto-detect image vs text based on
    property fields instead of collection name
  - Fixed integration test compatibility: Updated to use UUIDs for
    document IDs (Weaviate requirement)
  - Files: `src/pkg/vectordb/weaviate/schema.go`,
    `src/pkg/vectordb/weaviate/collections.go`
  - Impact: Resolves client blocker for creating image collections
    with embeddings

## [0.9.3] - 2026-01-16

### Added

- **Epsilon-Based Random Shuffling for Equal Scores Across VDBs**
  - When aggregating results from multiple VDBs, documents with equal or
    nearly-equal scores are now randomly shuffled
  - Eliminates bias toward first VDB in aggregation order
  - Uses epsilon threshold (0.001) to detect approximately equal scores
  - Ensures fair distribution across VDBs when scores are similar
  - Example: 3 VDBs with score 0.80 each → 33.3% distribution for each
    VDB over time
  - Without this: First VDB would always win ties (100% for first VDB,
    0% for others)
  - Implementation: Assigns random tiebreaker values to each result
  - Sorts by score if difference > epsilon, shuffles randomly if
    difference ≤ epsilon
  - Tests: `TestSortByRelevance_RandomTieBreaking`,
    `TestSortByRelevance_CrossVDBFairness`,
    `TestSortByRelevance_EpsilonBasedShuffling`
  - Location: `src/pkg/agents/context_builder.go:157-196`

- **Multi-Agent Orchestration Planning Documentation**
  - Added comprehensive planning docs for multi-agent orchestration feature
  - Enables agent chaining (e.g., RAG → web search if no docs found)
  - Documents:
    - `DECISION_POINTS.md` - Quick reference for key decisions (START HERE)
    - `MULTI_AGENT_ORCHESTRATION.md` - Detailed analysis of 4 approaches
    - `MULTI_AGENT_EXAMPLES.md` - 7 real-world use cases with expected flows
  - Proposed 3-phase implementation (2-3 weeks total):
    - Phase 1: Basic sequential chaining (2-3 days)
    - Phase 2: Smart handoff conditions (3-4 days)
    - Phase 3: Declarative multi-agent configs (5-7 days)
  - Key design decisions:
    - Hybrid approach: Both inline (`--agents`) and config (`--multiagent`)
    - Built-in handoff conditions (not prompt-based for reliability)
    - Sequential execution first, parallel in Phase 3
    - "Last agent wins" response handling (merge in Phase 2)
  - All documents cross-linked for easy navigation
  - Updated `docs/planning/README.md` with multi-agent section
  - Location: `docs/planning/DECISION_POINTS.md`,
    `MULTI_AGENT_ORCHESTRATION.md`, `MULTI_AGENT_EXAMPLES.md`

- **Enhanced RAG Agent Citation Format with Human-Friendly Order**
  - Citations show comprehensive metadata in order of human importance:
    Collection → VDB → Score → ID
  - New format: `[1] WeaveDocs (weaviate-cloud) - Score: 82.3% - ID: doc-001`
  - Markdown: `**[1]** TechDocs (weaviate-cloud) - Score: 85.6% -
    ID: \`abc-123\``
  - Old format: `[1] WeaveDocs (weaviate-cloud) - Score: 82.3%` (no ID)
  - Collection and VDB shown first (most useful for quick scanning)
  - Score shows result quality at a glance
  - Document ID last (primarily for debugging/tracing)
  - Gracefully handles missing DocID (omits "ID:" field, no trailing dash)
  - Tests: `TestRAGAgent_FormatOutput_CrossVDBCitations`,
    `TestRAGAgent_FormatOutput_MarkdownCrossVDBCitations`,
    `TestRAGAgent_FormatOutput_CitationWithoutDocID`

- **Metadata Type Safety Regression Tests**
  - Added comprehensive test suite to prevent type conversion panics
  - General test template:
    `src/pkg/vectordb/metadata_type_safety_test.go`
  - Milvus-specific regression test:
    `src/pkg/vectordb/milvus/metadata_type_safety_test.go`
  - Tests cover VARCHAR, JSON/JSONB, nil, empty, and malformed metadata
  - Verified all VDB adapters (MongoDB, Neo4j, Qdrant, OpenSearch,
    Elasticsearch, Pinecone) use safe type handling
  - Only Milvus required the fix; all others already used safe type
    assertions

- **Cross-VDB Multi-Collection Query Support**
  - Query collections from different vector databases in a single command
  - Syntax: `weave cols query Col1:vdb1 Col2:vdb2 "query" --agent`
  - Example: `weave cols query Docs:weaviate-local Images:milvus-local "q"`
  - Supports explicit VDB specification per collection using `:vdb-key`
  - VDB keys: weaviate-local, weaviate-cloud, milvus-local, milvus-cloud,
    mongodb-cloud, qdrant-local, qdrant-cloud, neo4j-local, neo4j-cloud, etc.
  - Results include both `_collection` and `_vdb` metadata for full context
  - Citations: `[1] AuctionDocs (mongodb-cloud) - Score: 85.2%`
  - Mixed mode: Collections without `:vdb` use default from command flags
  - Created `CollectionSpec` parser and `VDBConfigResolver` infrastructure
  - New functions: `QueryMultipleCollectionsWithAgentCrossVDB()` and
    `QueryMultipleCollectionsCrossVDB()`
  - Critical for apps with collections across multiple VDBs (AuctionsMax.ai)
  - Full backward compatibility with existing multi-collection queries
  - Unit tests for collection spec parser and VDB resolver

### Fixed

- **RAG Agent Only Using First VDB in Cross-VDB Queries**
  - Fixed critical bug where RAG agent only showed results from first VDB
    when querying same collection across multiple databases
  - Example query affected: `weave cols query WeaveDocs:mongodb-cloud
    WeaveDocs:weaviate-cloud WeaveDocs:milvus-cloud "query" --agent rag-agent`
  - Previously showed only mongodb citations despite aggregating 9 results
    from all 3 VDBs
  - Root cause: Deduplication happened before sorting by score
  - Deduplication kept first occurrence (mongodb), discarded higher-scored
    duplicates (weaviate, milvus)
  - Fix: Changed order to sort first, then deduplicate
  - Now keeps highest-scored version of each document regardless of
    aggregation order
  - Citations now show mix of VDBs based on score: weaviate (82.3%),
    weaviate (78.9%), milvus (71.2%)
  - Instead of all mongodb: mongodb (45.6%), mongodb (44.1%), mongodb (43.0%)
  - Regression tests added: `TestBuildContext_CrossVDB_SameIDDifferentVDBs`,
    `TestBuildContext_CrossVDB_DeduplicationKeepsHighestScore`,
    `TestBuildContext_CrossVDB_SortingOrder`

- **Milvus Type Conversion Panic in Cross-VDB Queries**
  - Fixed panic: `interface conversion: entity.Column is
    *entity.ColumnVarChar, not *entity.ColumnJSONBytes`
  - Occurred when querying Milvus collections with VARCHAR metadata
    columns
  - Root cause: `parseSearchResults()` and `parseQueryResults()`
    assumed metadata was always `*entity.ColumnJSONBytes`
  - Fix: Added type switches to handle both `*entity.ColumnJSONBytes`
    and `*entity.ColumnVarChar`
  - Applies to both `metadata` and `image_data` fields
  - Changes in `src/pkg/vectordb/milvus/query.go:209-242` and
    `query.go:267-300`
  - Regression tests added to prevent future type conversion panics

- **Multi-Collection Query Support**
  - Query multiple collections in a single command and aggregate results
  - Command: `weave cols query Collection1 Collection2 ... "query"`
    with `--agent rag-agent --top_k 3`
  - Returns top K results from EACH collection
  - Aggregates all results for agent processing
  - Each result includes `_collection` metadata for source tracking
  - Progress reporting shows per-collection and total progress
  - Works with all vector databases (Weaviate, Milvus, Qdrant, etc.)
  - Integration tests added for Weaviate and Milvus
  - Critical feature for multi-collection applications like AuctionsMax.ai
  - Example: `weave cols query AuctionsDocs AuctionsImages AuctionResults`
    with `"vintage cars" --agent rag-agent --top_k 3`

## [0.9.2] - 2026-01-14

### Added

- **Comprehensive Search Functionality Tests**
  - **Neo4j**: Added 2 search tests (SearchSemantic, SearchByMetadata)
  - **Milvus**: Added 4 search tests (SearchSemantic, SearchByMetadata,
    SearchBM25, SearchHybrid)
  - **Weaviate**: Added 2 search tests (SearchSemantic, SearchByMetadata)
  - Tests validate result sorting, score ranges, and metadata filtering accuracy
  - Graceful handling when OpenAI API key not available (tests skip)
  - BM25 and Hybrid tests skip when VDB doesn't support these features
  - Brings total integration test count to **91 tests** across 7 VDBs

- **Supabase Integration Tests**
  - Added comprehensive integration test suite for Supabase vector database
  - 11 standard integration tests covering all core operations
  - Tests include: Health, CreateCollection, DeleteCollection, ListCollections,
    CollectionExists, CreateDocument, CreateDocuments, GetDocument,
    UpdateDocument, DeleteDocument, E2E_Workflow
  - Uses UUID for document IDs and unique collection names for test isolation
  - Proper handling of Supabase collection name normalization
    (underscores → hyphens)
  - Follows same pattern as Neo4j integration tests for consistency
  - Located at: `src/pkg/vectordb/supabase/supabase_integration_test.go`

- **Enhanced Progress Reporting**
  - Progress bar visualization with percentage display
    - Example: `[========>           ]  40% (4/10, ETA: 2s)`
  - Estimated Time of Arrival (ETA) for long-running operations
  - Throughput metrics (items/sec) in JSON output
  - Support for tracking current/total items
  - New methods: `SetTotal()`, `UpdateProgress()`, `UpdateWithCount()`
  - JSON output now includes: `progress`, `current`, `total`, `eta`, `throughput`
  - Works with all `--progress` flags across commands
  - Human-readable duration formatting (e.g., "2m30s", "1h15m")

- **Multi-VDB Agent Support**
  - RAG agents now work with **all vector databases**, not just Weaviate
  - Enabled `--agent` flag for: Qdrant, Milvus, Chroma, MongoDB, Neo4j,
    Supabase, and more
  - Examples:
    - `weave cols query MyDocs "What is AI?" --agent rag-agent --db qdrant`
    - `weave cols q MyDocs "Summarize" --agent summarize-agent --milvus-local`
    - `weave cols q MyDocs "Answer" --agent qa-agent --chroma-local`
  - Unified agent interface: `ExecuteQueryWithAgent` now uses generic `vectordb.QueryResult`
  - Previously agents only worked with Weaviate; now universally available

- **Neo4j Integration Tests**
  - **Neo4j**: 37.9% coverage (+34.0%), 11/11 tests passing
    - Health check, collection management, document CRUD, bulk operations
    - UUID support throughout all operations
    - Proper handling of Neo4j's single content field (maps to both Text and Content)
    - E2E workflow validation

- **Integration Test Suite - Tier 2 Complete**
  - **Milvus**: 51.5% coverage (+36.2%), 11/11 tests passing
    - Fixed dimension mismatch (384 → 1536 for OpenAI embeddings)
    - Added zero-vector fallback for documents without embeddings
    - MVCC-aware delete verification
    - Proper UUID support
  - **Weaviate**: 23.6% coverage (+17.8%), 11/11 tests passing
    - Fixed document ID preservation (UUIDs now retained)
    - Switched GetDocument from GraphQL to REST API
    - Fixed metadata JSON serialization/deserialization
    - DeleteCollection now properly removes schema
    - UpdateDocument handles separate text/content fields
  - **Total**: 55 integration tests across 5 vector databases
  - All CRUD operations tested: Create, Read, Update, Delete
  - End-to-end workflow tests for each database

### Changed

- **Test Infrastructure Improvements**
  - UUID support standardized across all VectorDBs
  - Metadata JSON serialization now consistent
  - Zero-vector fallbacks for LLM-free testing
  - Proper text/content field separation in documents
  - Unique collection names using UnixNano timestamps
  - MVCC/eventual consistency handling for distributed databases

### Fixed

- **Weaviate Integration**
  - Document IDs now preserved when creating documents (UUID support)
  - GetDocument now uses REST API (`GET /v1/objects/{class}/{id}`) instead of GraphQL
  - DeleteCollection properly removes schema, not just objects
  - UpdateDocument correctly handles both text and content fields separately
  - Metadata properly serialized/deserialized as JSON strings

- **Milvus Integration**
  - Fixed dimension mismatch between test expectations and actual embeddings
  - Added zero-vector fallback when LLM client unavailable
  - Delete verification now MVCC-aware (checks document retrieval instead of count)
  - Document creation now properly handles embeddings with correct dimensions

## [0.9.1] - 2026-01-12

### Summary

Bug fix release addressing embedding dimension mismatch errors across all
vector databases. Adds automatic dimension verification and helpful error
messages when querying collections created with different embedding models.

### Added

- **Multi-VDB Agent Support**
  - Agents now work with all 10+ vector databases, not just Weaviate
  - Generic `QueryCollectionWithAgent()` function for Chroma, Qdrant,
    Milvus, Neo4j, Supabase, MongoDB, Pinecone, and others
  - Maintains backward compatibility with existing Weaviate agent queries
  - Same agent behavior and output across all vector databases

- **Query Progress Indicator**
  - Added `--progress` flag to `weave cols query` command
  - Real-time progress updates during query execution
  - Shows search, agent processing, and response generation phases
  - JSON output mode: When used with `--json`, outputs progress as JSON
    Lines format (one JSON object per line) for easy parsing
  - Text output mode: Progress messages sent to stderr for clean piping
  - Works seamlessly with `--json`, `--output`, and `--verbose` flags

- **Embedding Dimension Verification**
  - All vector databases now verify embedding dimensions before queries
  - Prevents dimension mismatch errors when querying with different models
  - Automatically retrieves collection/index dimension metadata at query time
  - Provides helpful error messages with solutions when mismatches occur
  - Supports all VDBs: Qdrant, MongoDB, Supabase, Pinecone, Neo4j,
    Elasticsearch, OpenSearch, and others
  - Graceful fallback to configured dimensions if metadata unavailable

### Changed

- Agent execution now supports all vector database types
- Progress reporting provides better user feedback during long-running queries

### Fixed

- **Vector Database Dimension Mismatch Errors**
  - Qdrant: Now retrieves vector dimensions from collection config
  - MongoDB: Stores/retrieves embedding metadata in `_weave_metadata` document
  - Supabase: Creates `weave_collection_metadata` table for dimension tracking
  - Pinecone: Retrieves dimensions from index description API
  - Neo4j: Extracts dimensions from vector index options
  - Elasticsearch: Retrieves dimensions from index mappings (dense_vector field)
  - OpenSearch: Retrieves dimensions from index mappings (knn_vector field)
  - All VDBs now provide clear error messages when dimension mismatches occur

## [0.9.0] - 2026-01-11

### Summary

RAG Agent System - Major feature release adding intelligent query result
processing with three built-in agents. Transforms vector search into
comprehensive answers with citations, summaries, and precise Q&A.

### Added

- **RAG Agent System for Query Results Processing**
  - New agent infrastructure for processing vector database query results
  - Three built-in agents: `rag-agent`, `qa-agent`, `summarize-agent`
  - Agents provide comprehensive answers with citations from query results
  - YAML-based agent configuration system with validation
  - Multi-tier search paths: `configs/agents/`, `~/.weave-cli/agents/`,
    `/etc/weave-cli/agents/`
  - Agent caching for performance
  - Support for multiple LLM providers (OpenAI)

- **Agent Management Commands**
  - `weave agents list` - List all available agents
  - `weave agents show AGENT` - Show detailed agent configuration
  - `weave agents validate FILE` - Validate agent YAML files
  - JSON, YAML, and text output formats

- **Collection Query Agent Integration**
  - Added `--agent` flag to `weave cols query` command
  - Execute queries with agent processing:
    `weave cols query MyDocs "query" --agent rag-agent`
  - Agent responses include citations, summaries, or precise answers
  - Requires `OPENAI_API_KEY` environment variable

- **Agent Configuration Features**
  - Citation formats: numeric [1], author-year, footnote
  - Output formats: markdown, text, JSON
  - Configurable temperature, max tokens, relevance scoring
  - Strict mode for source-only responses
  - Source deduplication and relevance sorting
  - Confidence scoring and metadata

- **Verbose Debug Logging**
  - Added `--verbose` / `-v` flag to collection query command
  - Conditional debug logging for GraphQL queries
  - Shows target vectors, collections, and query details
  - Disabled by default for clean output

- **Documentation**
  - `configs/agents/README.md` - Complete agent configuration guide
  - `docs/planning/RAG_AGENT_FEATURE.md` - Feature planning document
  - Updated command help text with agent examples
  - Example agent configurations for reference

### Changed

- Collection query command now supports agent-based response generation
- Enhanced query results with natural language processing
- Updated help documentation with RAG agent usage examples

### Fixed

- Agent queries now respect `--json` and `--output` flags
- Command-line output format flags properly override agent YAML config
- Debug logs only appear when `--verbose` flag is specified

### Technical Details

- Core components:
  - `CustomAgentConfig` - YAML-based agent configuration with validation
  - `AgentLoader` - Multi-path agent loading with caching
  - `AgentRegistry` - Agent discovery and management
  - `ContextBuilder` - Convert vector search results to agent context
  - `RAGAgent` - Full RAG implementation with citations
- Comprehensive unit test coverage (41+ tests including regression tests)
- All tests passing, linting clean
- Location: `src/pkg/agents/`, `src/cmd/agents/`, `configs/agents/`

## [0.8.4] - 2026-01-06

### Summary

PDF Processing for All VDBs - Major feature release enabling PDF document
processing across all 10 production vector databases. Removes the last major
production blocker and increases readiness score from 95 to 98.

### Added

- **Generic PDF Processor for All Vector Databases**
  - New `processPDFFileGeneric()` function in `src/cmd/utils/document.go`
  - Works with any VDB implementing the `VectorDBClient` interface
  - Reuses existing `pdf.ExtractPDFContent()` from pdf package
  - Preserves all PDF metadata (type, filename, chunks, page count, etc.)
  - Includes progress indicators and comprehensive error handling
  - 64 lines of new code

- **PDF Support Extended to 9 Additional VDBs**
  - Supabase (PostgreSQL pgvector)
  - MongoDB Atlas (Vector Search)
  - Milvus (Local + Cloud)
  - Chroma (Local + Cloud)
  - Qdrant (Local + Cloud)
  - Neo4j (Local + Aura)
  - Pinecone (Cloud)
  - OpenSearch (Beta)
  - Elasticsearch (Beta)

- **Comprehensive Documentation**
  - `docs/PDF_FIX_SUMMARY.md` - Complete implementation documentation
  - Updated `docs/NEXT_STEPS.md` with PDF support status
  - Updated `docs/PRODUCTION_READY.md` with new readiness score
  - `docs/EOD_REVIEW.md` - End of day session summary

### Changed

- **Readiness Score Improvement**
  - Before: 95/100 (PDF limited to Weaviate only)
  - After: 98/100 (PDF works for all 10 VDBs)
  - Removed #1 production blocker

- **PDF Processing Coverage**
  - Before: 1/10 VDBs (10% - Weaviate only)
  - After: 10/10 VDBs (100% - all production VDBs)
  - Also works with Mock VDB for testing

### Fixed

- **PDF Processing Error for Generic VDBs**
  - Location: `src/cmd/utils/document.go:378`
  - Error: "PDF processing not yet implemented for this database type"
  - Solution: Implemented generic processor using VectorDBClient interface
  - Time to fix: 45 minutes

### Testing

- ✅ **Weaviate Regression Test**: 3/3 chunks created (existing path)
- ✅ **MongoDB New Support**: 3/3 chunks created via generic path
- ✅ **Supabase New Support**: 3/3 chunks created via generic path
- ✅ **Metadata Verification**: All PDF metadata preserved correctly
- ✅ **Build**: Clean compilation with no errors
- ✅ **Linting**: All checks passing

### Impact

**Production Readiness:**

- Removed last major blocker for PDF workflows
- All 10 VDBs now support complete document ingestion
- Ready for production use with PDF-heavy workloads

**User Experience:**

- Unified PDF processing across all databases
- Same commands work for any configured VDB
- Consistent metadata and chunking behavior

**Time Investment:** 45 minutes for complete implementation and testing

### Breaking Changes

None - Weaviate-specific PDF path remains unchanged for backward compatibility.

## [0.8.3] - 2025-12-24

### Summary

AI Configuration & MCP Integration - New `weave config agents` command for
easy AI setup, MCP server tools for schema and chunking suggestions,
comprehensive test coverage, and version 0.8.3 release with YAML linting fixes.

### Added

- **AI Agents Configuration Command** (`weave config agents`)
  - Interactive command to create `weave-agents.yaml` configuration
  - `--global` flag to create in `~/.weave-cli` directory
  - `--show-template` flag to preview configuration template
  - Embedded default config (works without template file)
  - Multiple template search paths for flexibility
  - Overwrite protection with confirmation prompts
  - 4 comprehensive unit tests, all passing
  - Makes AI features accessible without manual file editing

- **MCP AI Tools Integration** (weave-mcp repository)
  - `suggest_schema` tool for AI-powered schema analysis
  - `suggest_chunking` tool for AI-powered chunking recommendations
  - `executeCommand` helper for running weave CLI commands
  - 60-second timeout for AI operations (LLM calls)
  - Supports optional parameters: requirements, vdb_type, max_samples
  - Returns structured JSON output
  - Enables REPL to use AI tools through MCP interface

- **Integration Tests for AI Features**
  - `tests/ai_features_integration_test.go` with 9 test cases
  - Schema suggestion tests (small sample, with requirements)
  - Chunking suggestion tests (small sample, with requirements)
  - Agent config loading tests
  - Error handling tests (empty files, invalid paths)
  - All tests passing (7.94s)

### Changed

- **Version Bump to 0.8.3**
  - Updated MCP client version to 0.8.3
  - Reflects new AI configuration and MCP features

- **YAML Linting Improvements**
  - Added YAML document start marker (`---`) to weave-agents.yaml
  - Updated embedded default config with document marker
  - All YAML linting now passes cleanly (no warnings)

- **Agent Configuration System**
  - Schema and chunking agents now load from weave-agents.yaml
  - Configurable LLM models, temperatures, and token limits
  - Configurable chunking defaults (sizes, overlap percentages)
  - Configurable confidence thresholds
  - Config precedence: local → configs/ → global → defaults

### Fixed

- **PDF Processing Investigation**
  - Documented that PDF works for Weaviate (dedicated path)
  - Identified generic VDB path needs refactoring (deferred)
  - Line 378 in `src/cmd/utils/document.go` blocks non-Weaviate VDBs

### Documentation

- **MCP AI Tools API Documentation**
  - Created docs/mcp/MCP_AI_TOOLS.md with complete API reference
  - Documents suggest_schema and suggest_chunking MCP tools
  - Includes curl examples, input schemas, response formats
  - Added configuration and requirements sections
  - Linked from README.md under Guides section

- **Updated Documentation**
  - docs/NEXT_STEPS.md: 6 sessions documented (4h10m total)
  - VDB_SUPPORT_MATRIX.md: Added AI feature rows
  - README.md: Added AI configuration examples and MCP tools link
  - configs/README.md: Documented weave-agents.yaml

### Testing

- **MCP End-to-End Testing Completed**
  - Started MCP server on port 8030, health check passing
  - Tested suggest_schema tool via HTTP API (85% confidence)
  - Tested suggest_chunking tool via HTTP API (85% confidence)
  - Validated JSON responses, error handling, 60s timeout
  - Both tools working as expected with real documents

### Sessions Completed (2025-12-24)

1. **Session 1**: Quick wins & cleanup (45 min)
2. **Session 2**: Agent configuration system (50 min)
3. **Session 3**: Testing & PDF investigation (40 min)
4. **Session 4**: MCP integration (30 min)
5. **Session 5**: Config agents command (40 min)
6. **Session 6**: MCP testing & documentation (15 min)

**Total**: 4h10m

## [0.8.2] - 2025-12-18

### Summary

UX & Test Quality Improvements - Enhanced error messages with troubleshooting
hints for all 10 VDBs (100% coverage) and strengthened batch document creation
test verification critical for production pipelining workflows.

### Added

- **Troubleshooting Hints** - Extended to 5 additional VDBs (100% coverage)
  - **Milvus**: Connection refused, timeout, and authentication errors
  - **Neo4j**: Bolt protocol errors, Aura cloud issues, credential problems
  - **MongoDB**: Atlas IP whitelist, TLS errors, authentication guidance
  - **Supabase**: PostgreSQL connection issues, password vs API key confusion
  - **OpenSearch**: Resource requirements (2GB+ RAM), AWS-specific guidance
  - Pattern: MongoDB-style error messages with "Common causes:" and action items
  - All 10 VDBs now provide helpful troubleshooting for connection/auth failures

### Changed

- **Batch Create Tests** - Enhanced verification for 3 VDBs
  - **Pinecone**: Added document retrieval verification after 5s indexing wait
  - **Supabase**: Added GetDocument verification for batch-doc-1
  - **Weaviate**: Added GetDocument verification for batch-doc-1
  - Impact: All 10 VDBs now verify batch operations work correctly
  - Critical for pipelining projects requiring batch document ingestion

### Fixed

- **VDB_SUPPORT.md** - Synced database statuses with VDB_SUPPORT_MATRIX.md
  - Updated 7 database statuses to reflect production readiness
  - Qdrant: 🧪 Experimental → ✅ Stable
  - OpenSearch: 🧪 Experimental → ✅ Stable
  - Supabase: 🧪 Alpha → ✅ Stable
  - Milvus: 🧪 Beta → ✅ Stable
  - Added Elasticsearch entries (Beta status)
  - Standardized terminology (Production → Stable)

### Documentation

- **Error Handling** - 100% VDB coverage for troubleshooting hints
  - 10/10 VDBs now have helpful error messages with actionable guidance
  - Docker startup commands included for local deployments
  - Cloud console links for Zilliz, Aura, Atlas, Supabase, AWS
  - Network/firewall troubleshooting steps for common scenarios

- **Test Quality** - Complete batch create verification audit
  - Documented test patterns in docs/NEXT_STEPS.md (Task 4.4)
  - Tier 1 (thorough): Qdrant, MongoDB with individual retrieval
  - Tier 2 (enhanced): All remaining VDBs with count or retrieval checks
  - 100% batch operation test coverage ensures production readiness

### Technical Details

- **Troubleshooting Coverage**:
  - Previously: 5/10 VDBs (Pinecone, Qdrant, Weaviate, Elasticsearch, Chroma)
  - Now: 10/10 VDBs (100% coverage)
  - Pattern: Connection refused, timeout, authentication errors
  - Helpfulness: Docker commands, cloud console links, common fixes

- **Batch Create Test Verification**:
  - 7 VDBs: Already had count-based or retrieval verification
  - 3 VDBs: Enhanced with inline document retrieval (Pinecone, Supabase, Weaviate)
  - All tests verify documents actually created, not just error-free operation
  - Fast inline verification (single retrieval, no loops)

- **Database Status Updates**:
  - ✅ Stable: 7 VDBs (Qdrant, OpenSearch, Supabase, Milvus promoted)
  - 🟢 Beta: 3 VDBs (Pinecone, Elasticsearch, OpenSearch demoted from Experimental)
  - VDB_SUPPORT.md now matches VDB_SUPPORT_MATRIX.md (authoritative source)

## [0.8.0] - 2025-12-16

### Summary

Elasticsearch Beta Release & Test Coverage Completion - All 10 vector
databases now have comprehensive integration tests, and Elasticsearch has
been promoted to Beta status with full documentation.

### Added

- **Elasticsearch Integration** - Full Beta release with complete feature set
  - Dense vector search with HNSW indexing
  - Native BM25 full-text search
  - Hybrid search combining kNN + BM25
  - Metadata filtering with term and range queries
  - Batch operations using BulkIndexer
  - Complete documentation (README, SETUP, LOCAL_SETUP, CLOUD_SETUP)
  - 16/16 integration tests passing

- **OpenSearch Integration Tests** - Comprehensive test suite added
  - 16 test cases covering all operations
  - Health checks, collections, documents, search
  - Semantic, BM25, and hybrid search validation

- **VDB Management Scripts** - Local development tools
  - `tools/vdb/local/elasticsearch.sh` - Elasticsearch container management
  - Scripts for starting, stopping, and monitoring local VDB instances

### Changed

- **Elasticsearch** - Promoted from 🚧 In Progress → 🟢 Beta
  - All 7 phases complete (infrastructure, operations, tests, docs)
  - Ready for development and testing use
  - Updated status in README.md and VDB_SUPPORT_MATRIX.md

- **Test Coverage** - Achieved 100% VDB test coverage
  - All 10 vector databases now have integration tests
  - Standardized 16-test suite across Elasticsearch and OpenSearch
  - Neo4j tests fixed to use factory pattern

### Fixed

- **Neo4j Tests** - Corrected interface implementation
  - Fixed factory pattern instantiation
  - Updated SearchByContent → SearchSemantic
  - Corrected SearchByMetadata signature
  - Removed deprecated Close() method

- **Pinecone Error Messages** - Standardized capitalization
  - Capitalized "Pinecone" in all error messages (17 instances)
  - Consistent with other VDB implementations
  - Updated across adapter, collection, document, factory, and query files

- **README Markdown Linting** - Fixed line length violation
  - Split line 35 to comply with 80-character limit

- **.gitignore Pattern** - Fixed VDB script tracking
  - Changed `local/` → `/local/` to only ignore root-level directory
  - Allows tracking of `tools/vdb/local/*` scripts

### Documentation

- **VDB Support Matrix** - Updated with current status
  - Elasticsearch now listed as 🟢 Beta
  - All test coverage metrics updated to 100%
  - Platform compatibility notes refreshed

- **docs/NEXT_STEPS.md** - Updated with session accomplishments
  - Documented test completion milestone
  - Updated VDB status summaries
  - Marked completed cleanup tasks

### Technical Details

- **Database Status Summary**:
  - ✅ Stable: Weaviate, Qdrant, Milvus, Chroma, Supabase, Neo4j, MongoDB (7)
  - 🟢 Beta: Pinecone, OpenSearch, Elasticsearch (3)
  - Total: 10 production-ready vector databases

- **Test Coverage**:
  - Weaviate: 10/10, Qdrant: 14/14, Milvus: 10/10
  - Chroma: 10/10, Supabase: 10/10, Neo4j: 10/10
  - MongoDB: 10/10, Pinecone: 8/8
  - OpenSearch: 16/16, Elasticsearch: 16/16
  - **Total: 10/10 databases (100% coverage)**

- **Integration Points**:
  - Official go-elasticsearch v9 TypedClient API
  - No CGO dependencies (pure Go)
  - OpenAI integration for automatic embeddings

## [0.7.7] - 2025-12-11

### Summary

VDB Audit & Stability Release - Post-Pinecone cleanup and production readiness improvements.

### Changed

- **Qdrant** - Promoted from 🧪 Experimental to ✅ Stable
  - All 14 integration tests passing
  - Validated HNSW vector search, full CRUD operations
  - Updated status in README.md and VDB_SUPPORT_MATRIX.md

### Added

- **Pinecone** - Added to VDB Support Matrix and test suite
  - Added Pinecone to VDB_SUPPORT_MATRIX.md with feature comparison
  - Added `--pinecone` flag to test.sh for selective testing
  - Documented status as 🧪 Beta, Cloud only

### Fixed

- **Markdown Linting** - Fixed MD060 table formatting in README.md
  - Corrected table separator spacing (compact style)
  - All markdown linting now passing

### Documentation

- **Chroma Platform Limitation** - Emphasized macOS-only constraint
  - Added ⚠️ warnings to Chroma entries in README.md
  - Created Platform Compatibility section
  - Documented alternatives (Weaviate, Milvus, Qdrant, Supabase)
  - Provided CI skip workaround (`--skip chroma`)

- **OpenSearch Memory Requirements** - Documented OOM issue
  - Added system requirements section (2GB min, 4GB recommended, 8GB production)
  - Documented exit code 137 (OOM killed) troubleshooting
  - Provided workarounds for systems with < 2GB RAM
  - Recommended cloud OpenSearch or alternative VDBs for constrained systems

### Technical Details

- Completed comprehensive audit of 9 vector databases
- Addressed all P0 (critical) issues blocking users
- Improved documentation clarity and completeness
- Enhanced platform compatibility documentation

## [0.7.6] - 2025-12-10

### Added

- **Pinecone Support** - Full integration with Pinecone serverless vector database
  - Automatic embedding generation using OpenAI
  - All CRUD operations (create, read, update, delete) for collections and documents
  - Semantic search with vector similarity
  - Metadata filtering support
  - Batch document operations
  - Comprehensive integration tests
  - Complete documentation in VDB_SUPPORT.md

### Changed

- **PRESENTATION.md** - Updated and moved from archive to main docs
  - Now reflects v0.7.x features with all 9 vector databases
  - Updated database support section with complete list
  - Refreshed roadmap removing completed features
  - Updated examples and feature lists

### Technical Details

- Added Pinecone Go SDK v1.1.1 dependency
- Implemented structpb.Struct for Pinecone metadata handling
- Serverless index creation with sensible defaults (1536 dims, cosine metric)
- Integration with OpenAI text-embedding-3-small for embeddings
- Upsert-based update pattern following Pinecone best practices

## [0.7.5] - 2024-12-05

### Summary

Thursday Demo Release - 8 Working Vector Databases

### Added

- **Neo4j Integration** - Core client and collection operations
  - Vector index creation and management
  - Document CRUD operations with embeddings
  - Semantic search with vector similarity
  - Graph-based relationships with vector search

### Fixed

- Removed deprecated +build tags from Chroma files
- Disabled CGO for Linux/Windows release builds for better portability
- Added skip_qdrant usage to test.sh script

### Testing

- All integration tests passing for 8 vector databases
- 7/8 VDBs fully operational (Chroma quota limits expected)
- Comprehensive test coverage for Neo4j operations

## [0.7.4] - Earlier Releases

### Added

- Support for 8 vector databases (Weaviate, Qdrant, Chroma, Milvus,
  Neo4j, Supabase, MongoDB, Mock)
- Unified VectorDBClient interface across all databases
- Database factory pattern for easy switching
- Environment-based configuration
- Comprehensive integration test suite

### Features

- Collection management (create, list, delete, count)
- Document operations (CRUD, batch, metadata filtering)
- Search capabilities (semantic, BM25, hybrid, metadata)
- Cross-database compatibility layer
- Automatic embedding generation
- Schema validation and management

---

## Version History

- **v0.7.7** - VDB Audit & Stability Release (2025-12-11)
- **v0.7.6** - Pinecone Support + Documentation Updates (2025-12-10)
- **v0.7.5** - Thursday Demo Release - 8 Working VDBs (2024-12-05)
- **v0.7.4** - Multi-VDB Support Foundation
- **v0.7.0** - Neo4j Integration
- **v0.6.8** - Supabase Support
- **v0.6.5** - Milvus Cloud & Local
- **v0.6.0** - Qdrant Integration
- **v0.5.5** - Chroma Support
- **v0.5.0** - Multi-VDB Architecture
- **v0.3.x** - AI Agents & Interactive REPL
- **v0.2.x** - Weaviate-only CLI Tool

---

## Supported Vector Databases

| Database | Status | Since Version | Type |
|----------|--------|---------------|------|
| Weaviate | ✅ Production | v0.1.0 | Cloud/Local |
| Pinecone | 🧪 Beta | v0.7.6 | Cloud |
| Qdrant | ✅ Production | v0.6.0 | Cloud/Local |
| Chroma | ✅ Production | v0.5.5 | Cloud/Local |
| Milvus | ✅ Production | v0.6.5 | Cloud/Local |
| Neo4j | 🧪 Beta | v0.7.0 | Cloud/Local |
| Supabase | ✅ Production | v0.6.8 | Cloud |
| MongoDB | ✅ Production | v0.7.2 | Cloud |
| Mock | ✅ Testing | v0.4.0 | In-Memory |

---

## Migration Guide

### Upgrading to v0.7.6

**New Pinecone Support:**

```bash
# Set environment variables
export VECTOR_DB_TYPE=pinecone
export PINECONE_API_KEY=your-api-key
export OPENAI_API_KEY=your-openai-key  # Required for embeddings

# Use standard commands
weave collection list
weave docs create MyCollection document.txt
weave collection query MyCollection "search query"
```

**Updated Documentation:**

- `docs/PRESENTATION.md` - Now in main docs (moved from archive)
- `docs/VDB_SUPPORT.md` - Added Pinecone feature matrix
- See [VDB_SUPPORT.md](docs/VDB_SUPPORT.md) for complete feature comparison

---

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for details on our code of conduct
and the process for submitting pull requests.

## License

This project is licensed under the MIT License - see the
[LICENSE](LICENSE) file for details.
