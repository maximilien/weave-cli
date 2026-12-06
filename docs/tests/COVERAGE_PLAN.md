# Go Coverage Plan

## Baseline and Goal

The unit-test baseline measured by `./test.sh --coverage` on 2026-09-04 is:

- Statements/lines: **16.13%** (`4,438 / 27,521`)
- Functions exercised: **31.28%** (`661 / 2,113`)
- Branches: not reported by the Go coverage tool

The long-term target is **80% statement coverage**. Because the current gap is
large, project coverage is ratcheted from the baseline in Codecov while patch
coverage targets 80%. Do not exclude meaningful production packages merely to
raise the percentage.

## Priorities

1. Cover untested execution and data paths: `pkg/executor`, `pkg/storage`,
   `pkg/mcp`, `pkg/mcpinstaller`, `pkg/health`, and `pkg/repl`.
2. Add command tests around argument validation and dependency boundaries for
   the zero-coverage `cmd/*` packages.
3. Raise high-impact core packages to 80%: `pkg/agents`, `pkg/config`,
   `pkg/evaluation`, `pkg/llm`, `pkg/pdf`, `pkg/pipeline`, and `pkg/stack`.
4. Exercise vector database adapters through deterministic fake HTTP/gRPC
   servers, emphasizing error handling, pagination, and response conversion.
5. Keep packages already above 80% from regressing: `embeddings`, `ollama`,
   `output`, `progress`, `ratelimit`, `version`, and `worker`.

## Near-Term Ratchet

The first coverage campaign began on 2026-09-05. Its targets were **20%**,
**25%**, and **30%** statement coverage. The v0.15.0 campaign adds **35%** and
**38%** checkpoints before **40%**; these milestones do not replace the
long-term 80% goal.

At the end of Day 23, the current source count makes these approximate
requirements:

| Target | Covered statements needed | Day 23 status |
| --- | ---: | ---: |
| 20% | 5,510 | Achieved (+12,400) |
| 25% | 6,887 | Achieved (+11,023) |
| 30% | 8,265 | Achieved (+9,645) |
| 35% | 9,642 | Achieved (+8,268) |
| 38% | 10,468 | Achieved (+7,442) |
| 40% | 11,019 | Achieved (+6,891) |
| 42% | 11,570 | Achieved (+6,340) |
| 45% | 12,397 | Achieved (+5,513) |
| 46% | 12,672 | Achieved (+5,238) |
| 50% | 13,774 | Achieved (+4,136) |
| 54% | 14,876 | Achieved (+3,034) |
| 55% | 15,151 | Achieved (+2,759) |
| 56% | 15,427 | Achieved (+2,483) |
| 57% | 15,702 | Achieved (+2,208) |
| 58% | 15,978 | Achieved (+1,932) |
| 60% | 16,529 | Achieved (+1,381) |
| 62% | 17,082 | Achieved (+828) |
| 64% | 17,633 | Achieved (+277) |
| 65% | 17,909 | Achieved (+298) |
| 66% | 18,184 | Achieved (+23) |
| 67% | 18,460 | Next checkpoint (-253) |

These counts are planning estimates. Use the percentage reported by
`./test.sh --coverage` because the denominator will change with production
code.

Beginning with Day 22 on 2026-09-24, the campaign advances in one-percentage-
point daily checkpoints: **65%**, then **66%**, continuing one rung at a time
toward **80%**. A daily slice may finish above its checkpoint, but that
overshoot does not skip the following day's rung. After validation on `main`,
raise the Codecov project target by exactly one percentage point for that day
unless the user explicitly requests a faster cadence.

### Day 1 — Small Reusable Packages (2026-09-05)

- Add deterministic tests for `pkg/health`, `pkg/metrics`, `pkg/server`, and
  `pkg/mcpinstaller`.
- Begin `pkg/storage` tests around paths, metadata, thumbnails, and failures.
- Avoid live services, credentials, fixed home-directory paths, and sleeps.
- Exit target: at least 18% overall, with no package above 80% regressing.

#### Day 1 Results

- Statements/lines: **18.01%** (`4,956 / 27,525`), an increase of 1.88
  percentage points and 518 covered statements from the baseline.
- Functions exercised: **35.97%** (`760 / 2,113`), an increase of 4.69
  percentage points and 99 exercised functions from the baseline.
- Package results include `pkg/vectordb` at 100%, `pkg/metrics` at 100%,
  `pkg/health` at 96.2%, `pkg/mcpinstaller` at 78.7%, `pkg/storage` at 67.3%,
  `pkg/server` at 64.7%, `cmd/query` at 63.6%, and `pkg/executor` at 36.6%.
- Added failure-path coverage that exposed and fixed acceptance of failed HTTP
  responses by MCP installer downloads.
- The 18% exit target was achieved without regressing packages already above
  80%.

### Day 2 — Execution Boundaries (2026-09-06)

- Cover `pkg/executor` planning, dispatch, error propagation, and cancellation.
- Cover testable `pkg/repl` parsing and command-routing behavior.
- Introduce narrow interfaces or injected functions only where they improve
  production boundaries; do not add test-only production hooks.
- Exit target: reach and stabilize 20% overall.

#### Day 2 Results

- Statements/lines: **20.18%** (`5,556 / 27,529`), an increase of 2.17
  percentage points and 600 covered statements from Day 1.
- Functions exercised: **38.29%** (`809 / 2,113`), an increase of 2.32
  percentage points and 49 exercised functions from Day 1.
- Raised `pkg/executor` from 36.6% to 77.0% and `pkg/repl` from 0% to 88.4%.
- Added `cmd/chunking` helper and validation coverage, bringing the package to
  73.2% and providing margin above the project milestone.
- Made executor retry backoff context-aware so cancellation stops immediately
  instead of waiting for the next retry interval.
- The 20% exit target was achieved, so the Codecov project target advances to
  20%.

### Day 3 — Commands and Evaluation (2026-09-07)

- Test `cmd/eval`, `cmd/config`, and root command argument/flag validation.
- Use temporary configuration directories and fake providers.
- Prioritize invalid input, missing configuration, and provider failure paths.
- Exit target: at least 22.5% overall.

#### Day 3 Results

- Statements/lines: **23.27%** (`6,407 / 27,529`), an increase of 3.09
  percentage points and 851 covered statements from Day 2.
- Functions exercised: **42.64%** (`901 / 2,113`), an increase of 4.35
  percentage points and 92 exercised functions from Day 2.
- Raised `cmd/eval` from 0% to 63.0%, covering command contracts, datasets,
  evaluators, reports, benchmark helpers, and validation failures.
- Raised `cmd/config` from 2.9% to 15.9% with isolated environment-file,
  input, masking, database-display, and schema-formatting tests.
- Raised the root `cmd` package from 0% to 37.8% with flag, completion,
  configuration-failure, and usage-template coverage.
- The 22.5% exit target was exceeded with enough margin to absorb modest
  source growth before Day 4. Codecov remains at 20% until the 25% milestone.

### Day 4 — MCP, Stack, and Adapters (2026-09-08)

- Add protocol and response-conversion tests for `pkg/mcp`.
- Exercise `pkg/stack` rendering and orchestration without starting services.
- Add fake HTTP/gRPC coverage to the lowest vector database adapters.
- Exit target: reach and stabilize 25% overall.

#### Day 4 Results

- Statements/lines: **25.28%** (`6,960 / 27,529`), an increase of 2.01
  percentage points and 553 covered statements from Day 3.
- Functions exercised: **44.96%** (`950 / 2,113`), an increase of 2.32
  percentage points and 49 exercised functions from Day 3.
- Raised `pkg/mcp` from 0% to 76.1% with HTTP and stdio JSON-RPC lifecycle,
  authentication, malformed-response, cancellation, and validation coverage.
- Raised `pkg/stack` from 18.5% to 33.2% through isolated checkpoint,
  dependency, error-rendering, and ingestion-helper tests without starting
  services.
- Raised the Weaviate adapter from 5.6% to 16.7% with fake HTTP coverage for
  health and schema protocols plus nested schema and query-result conversion.
- The 25% exit target was achieved with 77 covered statements of margin, so
  the Codecov project target advances to 25%.

### Day 5 — Consolidate and Start 30% (2026-09-09)

- Fill branch and error-path gaps exposed by the coverage report.
- Remove flakes and duplicated fixtures introduced during the campaign.
- Select the next high-yield slices in `cmd/stack`, `cmd/eval`, `pkg/repl`, and
  the Weaviate adapter for the 30% campaign.
- Exit target: keep 25% green and publish the measured path to 30%.

#### Day 5 Results

- Statements/lines: **27.06%** (`7,450 / 27,529`), an increase of 1.78
  percentage points and 490 covered statements from Day 4.
- Functions exercised: **46.85%** (`990 / 2,113`), an increase of 1.89
  percentage points and 40 exercised functions from Day 4.
- Raised `cmd/stack` from 0% to 33.8% with isolated tests for all stack
  templates and runtime defaults, generated files, configuration validation,
  Cobra contracts, dashboard modes, and missing-stack or missing-config
  failures.
- Raised the Weaviate adapter from 16.7% to 30.8% with fake HTTP coverage for
  document creation, retrieval, deletion, bulk deletion, aggregation counts,
  metadata schema discovery, authentication, malformed responses, and server
  errors.
- No test starts Kubernetes, PM2, Milvus, or another external service. File
  generation and state checks run only in temporary working directories.
- The 25% ratchet remains green with 567 covered statements of margin. Reaching
  30% requires approximately 809 additional covered statements at the
  current source count.

### Day 6 — Queries and Command Catalogs (2026-09-10)

- Continue fake HTTP coverage for Weaviate query fallback, filtering, and
  result-conversion paths.
- Begin the zero-coverage command packages with the deterministic embeddings
  catalog and display paths.
- Exit target: exceed 28% overall and leave a measured final slice to 30%.

#### Day 6 Results

- Statements/lines: **28.49%** (`7,844 / 27,529`), an increase of 1.43
  percentage points and 394 covered statements from Day 5.
- Functions exercised: **47.52%** (`1,004 / 2,113`), an increase of 0.67
  percentage points and 14 exercised functions from Day 5.
- Raised the Weaviate adapter from 30.8% to 44.7% with fake HTTP coverage for
  near-text, near-image, BM25, hybrid and simple fallbacks, filter encoding,
  result conversion, malformed schemas, GraphQL failures, and transport
  errors.
- Raised `cmd/embeddings` from 0% to 93.9% with catalog integrity, API-key,
  database filtering, compatibility display, and collection recommendation
  coverage.
- Tests remain isolated from live services, credentials, and developer home
  state. The 25% ratchet now has 961 covered statements of margin.
- Reaching 30% requires approximately 415 additional covered statements at
  the current source count.

### Day 7 — Command Boundaries and 30% (2026-09-10)

- Promote the isolated agent lifecycle suite into the default unit lane and
  cover command construction, display, editing, copying, and deletion.
- Cover MCP validation, JSON-RPC command flows, argument parsing, and result
  rendering with a deterministic local HTTP server.
- Cover VDB command contracts, helpers, filtering, and configuration display.
- Exit target: reach and stabilize 30% overall.

#### Day 7 Results

- Statements/lines: **30.18%** (`8,307 / 27,529`), an increase of 1.69
  percentage points and 463 covered statements from Day 6.
- Functions exercised: **49.27%** (`1,041 / 2,113`), an increase of 1.75
  percentage points and 37 exercised functions from Day 6.
- Raised `cmd/agents` from 0% to 70.2%, `cmd/mcp` from 0% to 90.1%, and
  `cmd/vdb` from 0% to 87.3%.
- All promoted and new unit tests use temporary directories, isolated
  configuration, or a local fake server; none requires credentials or a live
  external service.
- The 30% milestone is achieved with 48 covered statements of margin, so the
  Codecov project target advances to 30% for v0.14.0.

### Day 8 — Command Completion and 35% (2026-09-11)

- Cover the remaining pipeline and serve command boundaries.
- Exercise document display, aggregation, schema conversion/export, vector
  database selection, and batch-processing helpers without live services.
- Remove duplicate native OCR linker flags from local quality scripts.
- Exit target: reach and stabilize 35% overall.

#### Day 8 Results

- Statements/lines: **35.04%** (`9,647 / 27,531`), an increase of 4.86
  percentage points and 1,340 covered statements from Day 7.
- Functions exercised: **53.50%** (`1,131 / 2,114`), an increase of 4.23
  percentage points and 90 exercised functions from Day 7.
- Raised `cmd/pipeline` from 0% to 58.1%, `cmd/serve` from 0% to 80.0%,
  `cmd/utils` from 5.4% to 29.8%, and `cmd/document` from 11.1% to 23.4%.
- Tests use temporary directories, isolated environment variables, and a
  loopback server lifecycle; none requires credentials or a live service.
- Native OCR flags now contribute search paths only because gosseract already
  supplies the libraries, eliminating duplicate-library linker warnings.
- The Codecov project target advances to 35%; patch coverage remains 80%.

### Day 9 — Adapter Protocols and Agent Orchestration (2026-09-12)

- Add deterministic protocol coverage to OpenSearch and Elasticsearch.
- Deepen output, reporting, and command-safety coverage in `pkg/agents`.
- Exit target: reach and stabilize 38% overall.

#### Day 9 Results

- Statements/lines: **38.22%** (`10,523 / 27,531`), an increase of 3.18
  percentage points and 876 covered statements from Day 8.
- Functions exercised: **58.37%** (`1,234 / 2,114`), an increase of 4.87
  percentage points and 103 exercised functions from Day 8.
- Raised the OpenSearch adapter from 8.3% to 69.7% and the Elasticsearch
  adapter from 10.3% to 73.3% with loopback protocol tests for collection,
  document, bulk, schema, health, and query behavior.
- Raised `pkg/agents` from 38.4% to 62.1% with output formatting, report
  generation and fallback, Bash command validation, and progress-buffer tests.
- Tests require no credentials or live database services. The Codecov project
  target advances to 38%; patch coverage remains 80%.

### Day 10 — Core Orchestration and 40% (2026-09-13)

- Cover concurrent pipeline processing, resume state, dry runs, batching, and
  failure reporting.
- Exercise query, planning, evaluation, Bash, chunking, configuration, loader,
  and registry behavior in `pkg/agents`.
- Exit target: reach and stabilize 40% overall for v0.15.0.

#### Day 10 Results

- Statements/lines: **40.06%** (`11,028 / 27,531`), an increase of 1.84
  percentage points and 505 covered statements from Day 9.
- Functions exercised: **61.68%** (`1,304 / 2,114`), an increase of 3.31
  percentage points and 70 exercised functions from Day 9.
- Raised `pkg/pipeline` from 20.9% to 84.9% with deterministic processing,
  batching, resume, dry-run, progress, and failure-path tests.
- Raised `pkg/agents` from 62.1% to 81.7% with reasoning-agent contracts,
  safe Bash execution, chunking analysis, configuration resolution, and
  loader/registry lifecycle tests.
- Tests use temporary directories, fake HTTP transports, and recording clients;
  none requires credentials or a live service.
- The Codecov project target advances to 40%; patch coverage remains 80%.

### Day 11 — Validation and Reporting Boundaries (2026-09-14)

- Cover configuration validation, environment-independent path precedence,
  and LLM HTTP protocols.
- Exercise backup inventory, OCR fallback, collection comparison, collection
  statistics, and schema recommendation output.
- Exit target: exceed 42% overall and ratchet the project threshold to 42%.

#### Day 11 Results

- Statements/lines: **42.08%** (`11,586 / 27,531`), an increase of 2.02
  percentage points and 558 covered statements from Day 10.
- Functions exercised: **64.29%** (`1,359 / 2,114`), an increase of 2.61
  percentage points and 55 exercised functions from Day 10.
- Raised `pkg/llm` from 37.2% to 86.7%, `pkg/config` from 35.2% to 46.0%,
  `pkg/image` from 31.9% to 53.6%, `cmd/backup` from 7.9% to 32.0%,
  `cmd/collection` from 8.0% to 18.2%, `cmd/stats` from 26.4% to 59.1%, and
  `cmd/schema` from 24.2% to 74.2%.
- Tests use fake HTTP transports, temporary directories, mock databases, and
  captured output; none requires credentials or a live service.
- The Codecov project target advances to 42%; patch coverage remains 80%.

### Day 12 — Chroma Protocols and Configuration Paths (2026-09-15)

- Add deterministic collection, document, batch, metadata, schema, and search
  protocol coverage for Chroma.
- Exercise configuration loading, environment defaults, schema merging, fix
  application, command display, template, shell-completion, and sync paths.
- Exit target: reach and stabilize 45% overall.

#### Day 12 Results

- Statements/lines: **45.29%** (`12,463 / 27,521`), an increase of 3.21
  percentage points and 877 covered statements from Day 11.
- Functions exercised: **66.86%** (`1,414 / 2,115`), an increase of 2.57
  percentage points and 55 exercised functions from Day 11.
- Raised the Chroma adapter from 10.6% to 81.9%, `pkg/config` from 46.0% to
  60.8%, and `cmd/config` from 15.9% to 40.0%.
- Fixed Chroma semantic result conversion for the pinned SDK and made
  primitive metadata filtering consistent across create, update, and batch
  writes.
- Tests use loopback HTTP servers and temporary directories; none requires
  credentials, developer home state, or a live service.
- The Codecov project target advances to 45%; patch coverage remains 80%.

### Day 13 — Redis and MongoDB Adapter Protocols (2026-09-16)

- Exercise Redis collection, document, query, health, response conversion,
  pipelining, and server-error paths through an in-process RESP fixture.
- Exercise MongoDB collection, index, document, query, schema metadata,
  cursor decoding, and command-error paths through the driver's mock wire
  deployment.
- Exit target: move both adapters above 50% and ratchet overall coverage.

#### Day 13 Results

- Statements/lines: **46.88%** (`12,903 / 27,521`), an increase of 1.59
  percentage points and 440 covered statements from Day 12.
- Functions exercised: **69.65%** (`1,473 / 2,115`), an increase of 2.79
  percentage points and 59 exercised functions from Day 12.
- Raised the Redis adapter from 13.7% to 70.4% and the MongoDB adapter from
  10.9% to 59.4%.
- Tests use in-memory protocol connections and the MongoDB driver's mock
  deployment; none requires credentials or a live service.
- The Codecov project target advances to 46%; patch coverage remains 80%.

### Day 14 — Adapter Protocol Expansion and 50% (2026-09-17)

- Exercise Milvus collection, document, query, schema, health, conversion,
  and failure paths through an in-process SDK fixture.
- Exercise Qdrant collection, point, scroll, search, filter, conversion, and
  health paths through deterministic generated-client implementations.
- Cover the mock adapter lifecycle and Pinecone control plane without
  credentials or live services.
- Exit target: reach and stabilize 50% overall.

#### Day 14 Results

- Statements/lines: **50.06%** (`13,777 / 27,521`), an increase of 3.18
  percentage points and 874 covered statements from Day 13.
- Functions exercised: **73.66%** (`1,558 / 2,115`), an increase of 4.01
  percentage points and 85 exercised functions from Day 13.
- Raised Milvus from 11.1% to 61.3%, the mock adapter from 24.1% to 92.9%,
  Qdrant from 20.6% to 68.4%, and Pinecone from 9.6% to 35.6%.
- Tests use in-process SDK clients, generated gRPC client interfaces, and an
  in-memory HTTP transport; none requires credentials or a live service.
- The Codecov project target advances to 50%; patch coverage remains 80%.

### Day 15 — Complete the Adapter Floor (2026-09-18)

- Exercise Supabase SQL collection, document, query, schema, transaction, and
  failure paths with a deterministic `database/sql` driver.
- Exercise Neo4j Cypher behavior through a narrow query executor boundary.
- Cover Weaviate adapter query, fallback, collection, schema, validation, and
  error-conversion paths through its fake HTTP protocol server.
- Exercise Pinecone document and metadata operations through a narrow data
  plane boundary over the public SDK types.
- Exit target: bring every supported vector database adapter above 50%.

#### Day 15 Results

- Statements/lines: **54.32%** (`14,959 / 27,540`), an increase of 4.26
  percentage points and 1,182 covered statements from Day 14.
- Functions exercised: **77.21%** (`1,636 / 2,119`), an increase of 3.55
  percentage points and 78 exercised functions from Day 14.
- Raised Supabase from 21.4% to 80.6%, Neo4j from 15.1% to 83.0%, Weaviate
  from 44.7% to 52.9%, and Pinecone from 35.6% to 70.8%.
- Every supported vector database adapter now exceeds 50% statement coverage.
- Tests use deterministic SQL, HTTP, SDK, and query-executor fixtures; none
  requires credentials or a live service.
- The Codecov project target advances to 54%; patch coverage remains 80%.

### Day 16 — Collection Commands and PDF Context (2026-09-19)

- Exercise collection list, show, summary, query, cross-database query,
  delete-all, delete-schema, selector, flag, and cancellation paths with an
  isolated mock configuration.
- Exercise PDF fallback sizing, rendering-command detection, deterministic
  `pdftotext` page splitting, image captions, OCR context, metadata
  truncation, headings, and extraction failures.
- Exit target: raise low-coverage command behavior and move `pkg/pdf` above
  50% without live services or developer credentials.

#### Day 16 Results

- Statements/lines: **55.50%** (`15,286 / 27,540`), an increase of 1.18
  percentage points and 327 covered statements from Day 15.
- Functions exercised: **78.10%** (`1,655 / 2,119`), an increase of 0.89
  percentage points and 19 exercised functions from Day 15.
- Raised `cmd/collection` from 18.15% to 42.35% and `pkg/pdf` from 28.68% to
  56.84%.
- Tests use temporary configuration, mock database clients, temporary files,
  and a fake `pdftotext` executable; none requires a live service.
- The Codecov project target advances to 55%; patch coverage remains 80%.

### Day 17 — Document Command Boundaries (2026-09-20)

- Exercise document inspection for text, image, unsupported, missing, and
  invalid PDF inputs.
- Exercise Ghostscript and ImageMagick conversion helpers with temporary fake
  executables, including single-file, directory, recursive, and failure paths.
- Exercise document list, show, count, create, glob, storage-option, delete,
  cancellation, and command-contract paths with an isolated mock database.
- Exit target: raise `cmd/document` above 50% without credentials or live
  services.

#### Day 17 Results

- Statements/lines: **57.02%** (`15,704 / 27,540`), an increase of 1.52
  percentage points and 418 covered statements from Day 16.
- Functions exercised: **79.24%** (`1,679 / 2,119`), an increase of 1.14
  percentage points and 24 exercised functions from Day 16.
- Raised `cmd/document` from 23.44% to 58.30%.
- Tests use temporary configuration, files, directories, mock database
  clients, and fake conversion executables; none requires credentials or a
  live service.
- The Codecov project target advances to 57%; patch coverage remains 80%.

### Day 18 — Backup and Health Commands (2026-09-21)

- Preserve configured mock collections through the vector-database factory so
  command paths see the same collections declared in YAML.
- Exercise compressed and uncompressed backup creation, batched restore,
  overwrite, cross-database messaging, missing inputs, and remote-storage
  validation without network access.
- Exercise healthy and failed database checks, collection reporting, JSON,
  detail, summary, sorting, URL truncation, and progressive output.
- Exit target: move `cmd/backup` above 70%, raise root command coverage, and
  cross 58% overall.

#### Day 18 Results

- Statements/lines: **58.26%** (`16,050 / 27,547`), an increase of 1.24
  percentage points and 346 covered statements from Day 17.
- Functions exercised: **79.80%** (`1,691 / 2,119`), an increase of 0.56
  percentage points and 12 exercised functions from Day 17.
- Raised `cmd/backup` from 32.01% to 78.97%, root `cmd` from 37.78% to
  63.86%, and the mock adapter from 92.91% to 93.06%.
- Tests use temporary configuration and files plus in-memory mock clients;
  none requires credentials, network access, or a live service.
- The Codecov project target advances to 58%; patch coverage remains 80%.

### Day 19 — Configuration and Stack Boundaries (2026-09-21)

- Exercise configuration list, show, schema, create, update, validation, and
  agent-template paths with temporary files and isolated configuration.
- Exercise collection comparison and re-embedding validation through the
  configured in-memory mock adapter.
- Exercise PM2, Kubernetes, and cluster status, deletion, and failure paths
  through temporary fake executables.
- Exit target: cross and stabilize 60% overall without live services.

#### Day 19 Results

- Statements/lines: **60.07%** (`16,547 / 27,547`), an increase of 1.81
  percentage points and 497 covered statements from Day 18.
- Functions exercised: **81.03%** (`1,717 / 2,119`), an increase of 1.23
  percentage points and 26 exercised functions from Day 18.
- Raised `cmd/config` from 40.00% to 58.92%, `cmd/collection` from 42.35% to
  49.83%, and `pkg/stack` from 33.22% to 48.47%.
- Tests use temporary homes, configuration files, in-memory mock clients, and
  fake process executables; none requires credentials or a live service.
- The Codecov project target advances to 60%; patch coverage remains 80%.

### Day 20 — Command Utilities and Configuration Boundaries (2026-09-22)

- Exercise shared vector-database dispatch, processing reports, glob matching,
  display helpers, confirmations, and collection-spec resolution.
- Exercise multi-prompt environment-file creation and updates while preserving
  buffered piped input between prompts.
- Exercise stack backup pagination, compression, missing collections, and
  output failures with in-memory mock clients and temporary files.
- Exercise statistics output formats, doctor remediation guidance, REPL
  configuration diagnostics, and schema-agent document sampling.
- Make the coverage summary visually enforce the 80% target: green at or
  above 80%, yellow from 79% through 79.99%, and red below 79%.
- Exit target: cross and stabilize 62% overall without live services.

#### Day 20 Results

- Statements/lines: **62.17%** (`17,128 / 27,551`), an increase of 2.10
  percentage points and 581 covered statements from Day 19.
- Functions exercised: **83.53%** (`1,770 / 2,119`), an increase of 2.50
  percentage points and 53 exercised functions from Day 19.
- Raised `cmd/utils` from 29.80% to 35.14%, `cmd/config` from 58.92% to
  66.07%, `cmd/stack` from 33.84% to 44.02%, `cmd/stats` from 59.09% to
  78.18%, and `pkg/config` from 60.77% to 66.42%.
- Tests use temporary homes and files, in-memory mock clients, and isolated
  input streams; none requires credentials or a live service.
- The Codecov project target advances to 62%; patch coverage remains 80%.

### Day 21 — Remote Protocol and Interactive Boundaries (2026-09-23)

- Exercise the Opik dataset lifecycle, item upserts, experiment synchronization,
  trace creation and completion, URL derivation, and API/transport failures
  through a local protocol fixture.
- Exercise S3-compatible upload, streaming, download, listing, existence, and
  deletion behavior plus backend failures through a local MinIO-style fixture.
- Exercise interactive configuration choices, validation retries, summaries,
  environment-file helpers, and minimal configuration generation with isolated
  input streams and temporary files.
- Exercise doctor text and JSON output, evaluation runner success and failure,
  result list/show formats, root initialization, and agent helper boundaries.
- Exit target: cross and stabilize 64% overall without credentials or live
  services.

#### Day 21 Results

- Statements/lines: **64.07%** (`17,652 / 27,551`), an increase of 1.90
  percentage points and 524 covered statements from Day 20.
- Functions exercised: **86.50%** (`1,833 / 2,119`), an increase of 2.97
  percentage points and 63 exercised functions from Day 20.
- Raised `pkg/evaluation` from 60.53% to 81.99%, `pkg/backup` from 60.96% to
  91.78%, `pkg/config` from 66.42% to 78.39%, `pkg/doctor` from 57.89% to
  73.10%, root `cmd` from 67.60% to 73.97%, and `pkg/agents` from 83.76% to
  86.53%.
- Tests use temporary files, isolated input streams, fake LLM responses, and
  localhost HTTP fixtures; none requires credentials or a live service.
- The Codecov project target advances to 64%; patch coverage remains 80%.

### Day 22 — Collection Display and Helm Workflows (2026-09-24)

- Exercise mock and local Weaviate collection listing, limits, JSON output,
  schema display, and metadata analysis with isolated fixtures.
- Run previously skipped Helm chart generation and template-copy tests from
  temporary fixture directories; exercise install and uninstall arguments and
  failures with a local fake executable.
- Exit target: reach the first one-percentage-point checkpoint at 65%.

#### Day 22 Results

- Statements/lines: **65.01%** (`17,910 / 27,551`), an increase of 0.94
  percentage points and 258 covered statements from Day 21.
- Functions exercised: **87.02%** (`1,844 / 2,119`), an increase of 0.52
  percentage points and 11 exercised functions from Day 21.
- Raised `cmd/utils` from 35.10% to 39.77% and `pkg/stack` from 48.47% to
  53.52%.
- Tests use temporary directories, a loopback Weaviate protocol fixture,
  in-memory mock collections, and a fake Helm executable. No live services or
  credentials are required.
- The Codecov project target advances one point to 65%; patch coverage remains
  80%.

### Day 23 — Document Ingestion and Read Paths (2026-09-25)

- Exercise generic text ingestion sequentially and with worker pools, including
  chunk metadata, missing collections, and missing files.
- Exercise legacy mock text and image ingestion for both current and legacy
  schema conventions, including metadata and encoded image data.
- Exercise document JSON and text reads plus collection summaries through local
  mock and loopback Weaviate fixtures.
- Exit target: reach the one-percentage-point checkpoint at 66%.

#### Day 23 Results

- Statements/lines: **66.08%** (`18,207 / 27,551`), an increase of 1.07
  percentage points and 297 covered statements from Day 22.
- Functions exercised: **87.49%** (`1,854 / 2,119`), an increase of 0.47
  percentage points and 10 exercised functions from Day 22.
- Raised `cmd/utils` from 39.77% to 46.22%.
- Tests use temporary files, in-memory mock clients, a loopback Weaviate
  fixture, and fake process boundaries; no credentials or live services are
  required.
- The Codecov project target advances one point to 66%; patch coverage remains
  80%.

### Coverage update — 73.01% (2026-10-14)

- Statements/lines: **73.01%** (`20,116 / 27,551`); function coverage:
  **95.38%** (`2,021 / 2,119`).
- Added deterministic fake-Weaviate coverage for collection creation,
  counting, deletion, schema export, and document clearing, plus a pipeline
  ingest report path for unsupported file types.
- The measured result clears 73%; the Codecov project ratchet advances one
  point from 66% to 67% under the daily-rung policy. Patch coverage remains
  80%; the next project ratchet step is 68%.

### Coverage update — 73.56% (2026-10-15)

- Statements/lines: **73.56%** (`20,268 / 27,550`); function coverage:
  **95.47%** (`2,024 / 2,120`).
- Added isolated stack command fixtures for Kind/Minikube and PM2, setup/error
  paths for stack ingestion, and interactive config repair save/cancel coverage.
- Reused a single buffered stdin reader during interactive config repair so
  piped input is not lost between prompts.
- The explicit 73.5% checkpoint is met. The Codecov project ratchet advances
  one point from 67% to 68%; patch coverage remains 80%, and the next project
  ratchet step is 69%.

### Coverage update — 74.03% (2026-10-17)

- Statements/lines: **74.03%** (`20,395 / 27,550`); function coverage:
  **95.66%** (`2,028 / 2,120`).
- Added stack ingestion batch/retry paths using resumed-file fixtures, a
  configured stack-status path, Chroma collection-count behavior, safe config
  sync/completion paths, and PDF text/image ingestion through the mock client.
- Hardened the Qdrant no-server test to accept gRPC deadline/unavailable
  errors as connection failures.
- The 74% checkpoint is met. The Codecov project ratchet advances one point
  from 68% to 69%; patch coverage remains 80%, and the next project ratchet
  step is 70%.

### Coverage update — 74.50% (2026-10-18)

- Statements/lines: **74.50%** (`20,524 / 27,550`); function coverage:
  **96.42%** (`2,045 / 2,121`). The one-decimal coverage summary rounds to
  **74.5%**.
- Added real stdio MCP subprocess lifecycle and protocol-error tests,
  installer release parsing tests with a fake HTTP transport, stack
  auto-restart/checkpoint failure cases, and configuration recovery paths.
- The 74.5% checkpoint is met. The Codecov project ratchet advances one point
  from 69% to 70%; patch coverage remains 80%, and the next project ratchet
  step is 71%.

### Coverage update — 75.02% (2026-10-19)

- Statements/lines: **75.02%** (`20,669 / 27,550`); function coverage:
  **96.65%** (`2,049 / 2,120`). The full unit coverage lane passes.
- Added generic PDF ingestion coverage for text/image storage and failure paths,
  mock document update selection/content modes, and Milvus query fallback,
  schema inference, and collection lifecycle failures.
- The 75% checkpoint is met. Advance the Codecov project ratchet one point
  from 70% to 71%; patch coverage remains 80%, and the next project ratchet
  step is 72%.

### Coverage update — 75.5% (2026-10-20)

- Statements/lines: **75.5%** (`20,794 / 27,550`); function coverage:
  **96.70%** (`2,050 / 2,120`). The full unit coverage lane passes.
- Added Weaviate collection query coverage and MCP installer success, release
  asset, download/checksum, path, permission, and existing-install behavior.
- The 75.5% checkpoint is met. Advance the Codecov project ratchet one point
  from 71% to 72%; patch coverage remains 80%, and the next project ratchet
  step is 73%.

### Coverage update — 76.06% (2026-10-22)

- Statements/lines: **76.06%** (`20,955 / 27,550`); function coverage:
  **96.84%** (`2,053 / 2,120`). The one-decimal coverage summary rounds to
  **76.1%**.
- Added valid EXIF metadata extraction for byte and file inputs, evaluation
  dataset creation from templates and examples, mock document update coverage,
  and Weaviate document list/show coverage with a local fake server.
- The 76% checkpoint is met. The next Codecov project ratchet step is 73%,
  pending a green `main` validation run; patch coverage remains 80%.

### Coverage update — 77.15% (2026-10-23)

- Statements/lines: **77.15%** (`21,256 / 27,550`); function coverage:
  **97.12%** (`2,059 / 2,120`). The 77% checkpoint is met.
- Added collection listing presentation tests for Supabase, MongoDB, Chroma,
  Qdrant, Neo4j, and Milvus helpers at their shared VectorDBClient boundary.
  Local fixtures verify sorting, limits, counts, empty results, valid JSON,
  separate diagnostics, and client/list failures without external services.
- Raised `cmd/utils` to **68.79%** (`3,167 / 4,604`). Production code and
  coverage exclusions are unchanged.
- Passed the focused utility tests and `./lint.sh`, `./build.sh`, and
  `./test.sh --coverage`, including race checks and the vulnerability scan.
- Confirmed Build, Test, Lint, and Security green on the previous `main`
  checkpoint (`392c9fa`), then advanced the Codecov project target one point
  from 72% to 73%. Patch coverage remains 80%; the next project step is 74%.
  CI for this checkpoint must be checked after the consolidated push.

### Coverage update — 77.51% (2026-10-24)

- Statements/lines: **77.51%** (`21,353 / 27,550`), up 97 covered statements
  from 77.15%. The requested 77.5% checkpoint is met.
- Functions exercised: **97.22%** (`2,061 / 2,120`). Shared command utilities
  now cover **70.87%** (`3,263 / 4,604`) of statements.
- Added local HTTP fixture tests for document updates by ID, filename,
  original filename, and metadata; file content precedence; metadata
  preservation; invalid inputs; and list/update failures.
- Added deletion checks for exact IDs, filename patterns, unmatched filenames,
  missing criteria, and backend failures. Assertions check mutation targets
  and ensure invalid selections do not write.
- Focused race tests and the complete `./lint.sh`, `./build.sh`, and
  `./test.sh --coverage` gate passed. No production code or coverage exclusions
  changed.
- Confirmed Build, Test, Lint, and Security green on previous `main` commit
  `a101fe6`; raised Codecov project coverage exactly one point to **74%**.
  Patch coverage remains 80%; the next project step is 75%.
  CI for this checkpoint must be checked after the consolidated push.

### Coverage update — 78.00% (2026-10-25)

- Statements/lines: **78.00%** (`21,490 / 27,550`, unrounded 78.0036%),
  up 137 covered statements from 77.51%. The requested 78% checkpoint is met.
- Functions exercised: **97.59%** (`2,069 / 2,120`). Shared command utilities
  now cover **73.85%** (`3,400 / 4,604`) of statements.
- Added local HTTP fixture tests for document pagination, virtual listing,
  unavailable counts, empty collections, partial deletion, embedding
  compatibility diagnostics, and collection/database selection.
- Added multi-collection and cross-database aggregation tests that verify
  source labels and successful results survive other collection failures.
  Collection deletion tests verify pattern matching, mutation targets, and
  stopping after backend failure.
- Focused race tests and the full lint/build/coverage gate passed. Production
  code, coverage exclusions, and the 80% patch target are unchanged.
- Advanced the Codecov project target one point from 74% to **75%** after the
  green `a2ae354` checkpoint. The next project target is 76%.
  CI for this checkpoint must be checked after the consolidated push.

### Coverage update — 78.31% local (2026-10-26)

- Local macOS statements/lines: **78.31%** (`21,574 / 27,550`), up 84
  covered statements from 78.00%. The requested 78.25% checkpoint is met.
- Functions exercised: **97.64%** (`2,070 / 2,120`). Shared command utilities
  cover **74.96%** (`3,451 / 4,604`); configuration covers **89.37%**
  (`1,186 / 1,327`).
- Added extracted PDF-image tests for sequential filenames, EXIF fields,
  source/page metadata, optional context, legacy payload preservation,
  unavailable OCR warnings, and malformed base64 rejection.
- Added YAML editing tests for nested-array mutation and save/reload behavior,
  preservation of comments and unrelated fields, and invalid-path rejection
  without changing the in-memory document or file.
- Focused race tests and the full lint/build/coverage gate passed. Production
  code and coverage exclusions are unchanged.
- Confirmed the previous `7aac8bd` checkpoint green on CI; advanced Codecov's
  project target exactly one point to **76%**. Patch coverage remains 80%.
  The next project step is 77%; new checkpoint CI is checked after pushing.

Local and Linux CI totals must be reported separately: Chroma's macOS adapter
and Linux unsupported-platform stub compile different production code, along
with platform-specific command utilities. At the prior checkpoint, macOS
reported 78.00% (`21,490 / 27,550`) and Linux CI reported 77.56%
(`21,049 / 27,138`). Do not equate these denominators or change exclusions to
make them match.

### Coverage update — 78.51% local (2026-10-27)

- Local macOS statements/lines: **78.51%** (`21,629 / 27,550`), up 55
  covered statements from 78.31%. The requested 78.5% checkpoint is met.
- Functions exercised: **97.64%** (`2,070 / 2,120`). Shared command utilities
  cover **75.48%** (`3,475 / 4,604`); evaluation covers **88.09%**
  (`636 / 722`).
- Added dataset evaluation tests with isolated evaluator files and a mock LLM,
  checking required and optional thresholds, invalid regexes, missing
  definitions, error continuation, and recorded scores.
- Added local HTTP fixture tests for document listing, collection inspection,
  and clearing all collections, including empty results, backend failures,
  partial success, and deletion targets.
- Focused race tests and the full lint/build/coverage gate passed. Production
  code and coverage exclusions are unchanged.
- Confirmed the previous `849379e` checkpoint green on CI; advanced Codecov's
  project target exactly one point to **77%**. Patch coverage remains 80%.
  The next project step is 78%; new checkpoint CI is checked after pushing.
- Linux CI on the previous checkpoint measured **77.88%** (`21,134 / 27,138`);
  platform-specific builds mean this is not directly comparable to macOS.

### Coverage update — 78.81% local (2026-10-28)

- Local macOS statements/lines: **78.81%** (`21,713 / 27,550`), up 84
  covered statements from 78.51%. The requested 78.75% checkpoint is met.
- Functions exercised: **97.64%** (`2,070 / 2,120`). Shared command utilities
  cover **77.32%** (`3,560 / 4,604`) of statements.
- Added local HTTP fixture tests for collection inspection, sample retrieval
  failure, content truncation, YAML/JSON schema exports, and write failures.
- Focused race tests and the full lint/build/coverage gate passed. Production
  code and coverage exclusions are unchanged.
- Confirmed the prior `58b4943` checkpoint green on CI and advanced Codecov's
  project target exactly one point to **78%**. Patch coverage remains 80%; the
  next project step is 79%. New checkpoint CI is checked after pushing.
- Linux CI on the prior checkpoint measured **78.07%** (`21,187 / 27,138`);
  platform-specific builds mean this is not directly comparable to macOS.

### Coverage update — 79.09% local (2026-10-29)

- Local macOS statements/lines: **79.09%** (`21,788 / 27,550`), up 75
  covered statements from 78.81%. The requested 79% checkpoint is met.
- Functions exercised: **97.69%** (`2,071 / 2,120`). Shared command utilities
  cover **78.95%** (`3,635 / 4,604`) of statements.
- Added generated PDF and local HTTP fixture tests for chunk ingestion, partial
  backend failure, reporting, and missing input without external credentials.
- Added agent-query tests for image-specific limits, missing database
  configuration, and empty results that stop before invoking an agent.
- Focused race tests and the full lint/build/coverage gate passed. Production
  code and coverage exclusions are unchanged.
- Confirmed the prior `9b161a4` checkpoint green on CI and advanced Codecov's
  project target exactly one point to **79%**. Patch coverage remains 80%; the
  next project step is 80%. New checkpoint CI is checked after pushing.
- Linux CI on the prior checkpoint measured **78.39%** (`21,274 / 27,138`);
  platform-specific builds mean this is not directly comparable to macOS.

### Coverage update — 79.27% local (2026-10-30)

- Local macOS statements/lines: **79.27%** (`21,838 / 27,550`), up 50
  covered statements from 79.09%. The requested 79.25% checkpoint is met.
- Functions exercised: **97.69%** (`2,071 / 2,120`). Shared command utilities
  reached **80.02%** (`3,684 / 4,604`) of statements.
- Added generated PDF and local HTTP fixture tests for extracted-image uploads,
  reports, ordinary and memory-related backend errors, and text-only ingestion.
- Added generic semantic/keyword query success and failure tests, empty agent
  query checks, invalid database handling, and JSON metadata schema merging.
- Focused race tests and the full lint/build/coverage gate passed. Production
  code and coverage exclusions are unchanged.
- Confirmed the prior `e6609be` checkpoint green on CI and advanced Codecov's
  project target exactly one point to **80%**. Patch coverage remains 80%.
  New checkpoint CI is checked after pushing.
- Linux CI on the prior checkpoint measured **78.66%** (`21,348 / 27,138`);
  platform-specific builds mean this is not directly comparable to macOS.

### Coverage update — 79.52% local (2026-10-31)

- Local macOS statements/lines: **79.52%** (`21,908 / 27,550`), up 70
  covered statements from 79.27%. The requested 79.5% checkpoint is met.
- Functions exercised: **97.74%** (`2,072 / 2,120`). Pipeline coverage is
  **95.32%** (`265 / 278`); PDF coverage is **82.63%** (`314 / 380`).
- Added generated PDF and fake embedding tests for pipeline PDF ingestion,
  extraction and embedding errors, image extraction and filtering, and the
  fallback extractor. Added file-type alias and unreadable-hash checks.
- Focused race tests and the full lint/build/coverage gate passed. Production
  code and coverage exclusions are unchanged.
- The prior `cab9d4e` GitHub Actions workflows passed. Codecov rejected its
  upload because a token was required, so no Codecov status was published.
  Per the daily one-point ratchet, the project target advanced from 80% to
  **81%**; patch coverage remains 80%. This exceeds the current coverage and
  the long-term 80% statement milestone; the existing 1% threshold applies.
- Linux CI on the prior checkpoint measured **78.84%** (`21,395 / 27,138`);
  platform-specific builds mean this is not directly comparable to macOS.
  New checkpoint CI and upload status are checked after pushing.

### Coverage update — 79.80% local (2026-11-01)

- Local macOS statements/lines: **79.80%** (`21,984 / 27,550`), up 76
  covered statements from 79.52%. The requested 79.75% checkpoint is met.
- Functions exercised: **97.74%** (`2,072 / 2,120`). Shared command utilities
  cover **81.21%** (`3,739 / 4,604`); PDF covers **88.42%** (`336 / 380`).
- Added generated PDF and local fixture tests for pdfcpu text fallback, generic
  PDF text/image ingestion and failure handling, EXIF preservation, and
  collection-listing diagnostics for unavailable and empty databases.
- Focused race tests and the full lint/build/coverage gate passed. The initial
  coverage profile was incomplete and discarded; the final profile includes all
  expected 27,550 statements. Fixed the Codecov YAML line-length warning and
  confirmed YAML linting passes on the final gate. Production code and coverage
  exclusions are unchanged.
- The prior `f2deb04` GitHub Actions workflows passed; Codecov rejected its
  upload because a token was required. Per the daily one-point ratchet, the
  project target advanced from 81% to **82%**; patch coverage remains 80%.
  The target exceeds current measured coverage and the 80% long-term milestone.
- Linux CI on the prior checkpoint measured **79.11%** (`21,469 / 27,138`);
  platform-specific builds mean this is not directly comparable to macOS.
  New checkpoint CI and upload status are checked after pushing.

### Coverage update — 80.03% local (2026-11-02)

- Local macOS statements/lines: **80.03%** (`22,049 / 27,550`), up 65
  covered statements from 79.80%. The requested 80% checkpoint is met locally.
- Functions exercised: **97.83%** (`2,074 / 2,120`). Shared command utilities
  cover **82.58%** (`3,802 / 4,604`) of statements.
- Added local completion and database fixture tests for single-agent execution,
  text and JSON formatting, progress, and generic/Weaviate query wrappers.
  No external API or developer credentials are used.
- Focused race tests and the full lint/build/coverage gate passed. Production
  code and coverage exclusions are unchanged.
- A separate fixture exposed a multi-agent RAG chain issue: after the first
  agent, the chain passes `RAGOutput` to an agent expecting `RAGInput`, so the
  second completion does not run. This remains a follow-up, not a passing test.
- The prior `99d24e0` GitHub Actions workflows passed; Codecov rejected its
  upload because a token was required. Per the daily one-point ratchet, the
  project target advanced from 82% to **83%**; patch coverage remains 80%.
  The project target exceeds current measured coverage and the 80% milestone.
- Linux CI on the prior checkpoint measured **79.34%** (`21,532 / 27,138`);
  platform-specific builds mean this is not directly comparable to macOS.
  New checkpoint CI and upload status are checked after pushing.

### 80.25% checkpoint (2026-11-03)

- The full macOS local gate passed at **80.30%** statement coverage
  (`22,122 / 27,550`), up 73 covered statements from 80.03%. Function
  coverage was **97.88%** (`2,075 / 2,120`).
- Added isolated tests for doctor diagnostics, interactive configuration
  recovery, and batch re-embedding success and failure paths.
- The previous Linux CI run measured **79.57%** (`21,595 / 27,138`);
  platform-specific builds produce a different denominator. Verify this
  checkpoint's Linux coverage after pushing.
- Advanced the Codecov project target from 83% to **84%** under the daily
  ratchet. The previous CI upload was rejected because a token was required;
  a successful test job does not establish that Codecov received the report.

### 80.50% checkpoint (2026-11-04)

- The full macOS local gate passed at **80.50%** statement coverage
  (`22,178 / 27,550`), up 56 covered statements from 80.30%. Function
  coverage was **97.88%** (`2,075 / 2,120`).
- Added local completion fixtures for schema and chunking agents, deployed
  agent installation tests, and database environment diagnostics tests.
- The previous Linux CI run measured **79.85%** (`21,670 / 27,138`). Check
  the new run separately because platform-specific builds differ.
- Advanced the Codecov project target from 84% to **85%**. The previous
  upload was rejected because a token was required.

### 80.75% checkpoint (2026-11-06)

- The full macOS local gate passed at **80.77%** statement coverage
  (`22,251 / 27,550`), up 73 covered statements from 80.50%. Function
  coverage was **97.92%** (`2,076 / 2,120`).
- Added local Weaviate protocol tests for collection creation with default,
  text, image, named, and file schemas; assertions verify the requested class,
  property sets, embedding model selection, and deprecated alias precedence.
  Executor tests cover PATH preparation and non-JSON result formatting.
- Today's scheduled Security workflow on the previous checkpoint failed on
  GO-2026-6865 in `github.com/klauspost/compress v1.19.2`. Updated to the
  released fix, **v1.20.2**; module tidy/verification, MongoDB and storage race
  tests, and `govulncheck ./...` passed with no reachable vulnerabilities.
- Advanced the Codecov project target from 85% to **86%**, preserving the
  one-point ratchet. The project target exceeds current measured coverage;
  patch coverage remains 80%.
- The previous Linux CI run measured **80.05%** (`21,724 / 27,138`). Its
  Codecov upload was rejected because a token was required. Check this
  checkpoint's CI and upload separately after the consolidated push.

### 81% checkpoint (2026-11-07)

- The full macOS local gate passed at **81.03%** statement coverage
  (`22,325 / 27,550`), up 74 covered statements from the recorded 80.77%
  checkpoint. Function coverage was **97.97%** (`2,077 / 2,120`).
- Added isolated stack ingestion tests for client creation failures, missing
  credentials and source files, empty sources, corrupt checkpoints, missing
  resume files, completed checkpoints, and collection lookup/creation errors.
  Assertions verify database dimensions, target collection, and schema, and
  ensure completed work skips collection operations.
- Added scheduled and automatic restart failure tests that verify the old
  port-forward is cancelled before a restart error is returned. Tests use
  temporary filesystem/environment state and restore the database factory;
  no live services or developer credentials are used.
- `pkg/stack` reached **80.63%** (`687 / 852`). The full lint/build/coverage
  gate, focused race tests, and the local vulnerability scan passed.
- Advanced the Codecov project target from 86% to **87%**, preserving the
  one-point ratchet; patch coverage remains 80%.
- The previous checkpoint's Build, Test, Lint, and Security workflows passed.
  Linux CI measured **80.33%** (`21,799 / 27,138`); its Codecov upload was
  rejected because a token was required. Verify this checkpoint separately
  after the consolidated push because platform-specific builds differ.

### 81.25% checkpoint (2026-11-08)

- The full macOS local gate passed at **81.30%** statement coverage
  (`22,399 / 27,550`), up 74 covered statements from the recorded 81.03%
  checkpoint. Function coverage remained **97.97%** (`2,077 / 2,120`).
- Added local embedding-server and recording-database tests for normal,
  scheduled, and automatic stack ingestion. Assertions verify stored content,
  vectors and metadata, collection reuse/creation, persistence checks, and
  checkpoints containing both completed and skipped failed files.
- Added PDF inspection tests using a generated PDF and a fake text extractor.
  Assertions verify summary statistics, suppression of detailed output in
  summary mode, preview truncation, and the three-chunk preview limit.
- `pkg/stack` reached **85.80%** (`731 / 852`); `cmd/document` reached
  **71.14%** (`853 / 1,199`). Focused race tests and the full local gate passed;
  the vulnerability scan found no reachable vulnerabilities.
- Advanced the Codecov project target from 87% to **88%**, preserving the
  one-point ratchet; patch coverage remains 80%.
- The previous checkpoint's Build, Test, Lint, and Security workflows passed.
  Linux CI measured **80.60%** (`21,872 / 27,138`); its Codecov upload still
  required a token. Verify this checkpoint after the consolidated push.

### 81.5% checkpoint (2026-11-09)

- The full macOS local gate passed at **81.58%** statement coverage
  (`22,476 / 27,550`), up 77 covered statements from the recorded 81.30%
  checkpoint. Function coverage remained **97.97%** (`2,077 / 2,120`).
- Added recording-client coverage for collection creation across Milvus,
  Chroma, Qdrant, Neo4j, and Supabase; bulk document deletion routing;
  filename fallback, failed deletion diagnostics, and count errors.
- Added isolated PDF conversion tests for Ghostscript preference,
  ImageMagick fallback and explicit selection in file and directory modes,
  including assertions that source files remain intact.
- Focused race tests and the full lint/build/coverage gate passed. The fresh
  aggregate report is authoritative; focused package estimates can differ
  from the full unit lane.
- Advanced the Codecov project target from 88% to **89%**, preserving the
  one-point ratchet; patch coverage remains 80%.
- The previous checkpoint's CI workflows passed, with **80.86%** Linux
  coverage (`21,945 / 27,138`). Codecov still required an upload token.
  Check this checkpoint's CI separately after the consolidated push.

### 81.75% checkpoint (2026-11-10)

- The full macOS local gate passed at **81.76%** statement coverage
  (`22,525 / 27,550`), up 49 covered statements from the recorded 81.58%
  checkpoint. Function coverage reached **98.02%** (`2,078 / 2,120`).
- Added executor startup tests using an isolated MCP helper process, covering
  explicit/environment paths, tool discovery, successful tool execution,
  rejected tool lists, missing executables, and shutdown.
- Added retry recovery and exhaustion tests, including dependent-step behavior.
  Collection creation tests verify propagation of client, schema-validation,
  and creation errors, and that invalid inputs prevent creation calls.
- Focused race tests and the full lint/build/coverage gate passed.
- Advanced the Codecov project target from 89% to **90%**, preserving the
  one-point ratchet; patch coverage remains 80%.
- The previous checkpoint's CI workflows passed, with **81.15%** Linux
  coverage (`22,022 / 27,138`). Codecov still required an upload token.
  Check this checkpoint's CI separately after the consolidated push.

### 82% checkpoint (2026-11-11)

- The full macOS local gate passed at **82.05%** statement coverage
  (`22,604 / 27,550`), up 79 covered statements from the recorded 81.76%
  checkpoint. Function coverage reached **98.07%** (`2,079 / 2,120`).
- Added scheduled and automatic ingestion restart tests using fake kubectl
  processes and a recording database factory. Assertions verify cancellation
  and replacement of port-forwards, replacement client configuration, batch
  totals, and persisted retry attempts.
- Added evaluation command tests using a local completion server, verifying
  recorded completion failures, saved result summaries, and fallback to local
  evaluation when Opik configuration is unavailable.
- Focused race tests and the full lint/build/coverage gate passed.
- Initial CI exposed GO-2026-6859 in Go 1.26.10. Updated the toolchain and
  all workflow pins to **1.26.11**. Module tidy/verification, the complete
  local gate, and the vulnerability scan passed with the patched toolchain.
- Advanced the Codecov project target from 90% to **91%**, preserving the
  one-point ratchet; patch coverage remains 80%.
- The previous checkpoint's CI workflows passed, with **81.32%** Linux
  coverage (`22,068 / 27,138`). Codecov still required an upload token.
  Check this checkpoint's CI separately after the consolidated push.

### 82.25% checkpoint (2026-11-13)

- The full macOS local gate passed at **82.25%** statement coverage
  (`22,661 / 27,550`), up 57 covered statements from the recorded 82.05%
  checkpoint. Function coverage reached **98.11%** (`2,080 / 2,120`).
- Added benchmark command tests with a local completion server, verifying
  whitespace-trimmed agent names, missing-agent handling, saved comparisons
  and individual runs, failed completion summaries, and local-provider fallback.
- Added generated six-image PDF fixtures and inspection tests verifying image
  counts, average-size reporting, summary-mode suppression, the five-image
  preview limit, and image collection upload guidance.
- Focused race tests and the full lint/build/coverage gate passed. No external
  services or developer credentials are required by the new tests.
- Advanced the Codecov project target from 91% to **92%**, preserving the
  one-point ratchet; patch coverage remains 80%.
- The previous checkpoint's patched-Go security scan passed, while other CI
  runs failed during the runner package-download outage. Check this
  checkpoint's complete CI results after the consolidated push.

### 82.5% checkpoint (2026-11-14)

- The full macOS local gate passed at **82.50%** statement coverage
  (`22,730 / 27,550`), up 69 covered statements from the recorded 82.25%
  checkpoint. Function coverage remained **98.11%** (`2,080 / 2,120`).
- Added recording-client and local embedding-server tests for re-embedding:
  dimension changes, paginated reads, preserved document metadata/vectors,
  transient read errors, empty batches, embedding failures, and write failures.
- Added nested/empty schema display assertions, default collection-creation
  adapter routing, and PDF directory conversion partial-failure reporting.
- Focused race tests and the complete lint/build/coverage gate passed. The
  full-lane report is authoritative when focused coverage estimates differ.
- Advanced the Codecov project target from 92% to **93%**, preserving the
  one-point ratchet; patch coverage remains 80%.
- The previous checkpoint's workflows passed, with **81.82%** Linux coverage
  (`22,203 / 27,138`). Codecov still required an upload token. Verify this
  checkpoint's CI separately after the consolidated push.

### 82.75% checkpoint (2026-11-15)

- The full macOS local gate passed at **82.76%** statement coverage
  (`22,800 / 27,549`), up 70 covered statements from the recorded 82.50%
  checkpoint. Function coverage remained **98.11%** (`2,080 / 2,120`).
- A regression test reproduced `stack collections reset` failing to create a
  Milvus client because it used a new empty registry. The command now uses
  the registered adapter through `vectordb.CreateClient`.
- Added isolated reset lifecycle tests for forced/confirmed deletion,
  cancellation, retained collections, empty collections, list/client errors,
  and partial deletion failures that continue through remaining collections.
  Tests verify the selected database configuration and exact deletion targets.
- Tests use temporary state, a fake kubectl process, and a recording database
  factory; no real cluster or database is accessed. Focused race tests and
  the full lint/build/coverage gate passed.
- Advanced the Codecov project target from 93% to **94%**, preserving the
  one-point ratchet; patch coverage remains 80%.
- The previous checkpoint's workflows passed, with **82.07%** Linux coverage
  (`22,273 / 27,138`). Codecov still required an upload token. Verify this
  checkpoint's CI separately after the consolidated push.

### 83% checkpoint (2026-11-15)

- The full macOS local gate passed at **83.09%** statement coverage
  (`22,891 / 27,549`), up 91 covered statements from the recorded 82.76%
  checkpoint. Function coverage reached **98.16%** (`2,081 / 2,120`).
- Added isolated Pinecone semantic-query tests for embedding generation,
  default/custom result limits, hybrid fallback, result metadata/content,
  dimension mismatches, connection/query failures, and connection cleanup.
- Added single/batch write tests verifying vectors, content/text precedence,
  metadata preservation, image URL storage without binary image payloads,
  embedding/upsert errors, and rejection of invalid metadata before upsert.
- Pinecone reached **90.70%** (`429 / 473`). Focused race tests and the full
  lint/build/coverage gate passed. Fake transports and index connections
  isolate the tests from external services and credentials.
- Codecov's project target remains **94%**: the daily one-point increase was
  already applied for the earlier checkpoint on this same date. Patch coverage
  remains 80%.
- The previous checkpoint's workflows passed, with **82.32%** Linux coverage
  (`22,340 / 27,137`). Codecov still required an upload token. Verify this
  checkpoint's CI separately after the consolidated push.

### 83.25% checkpoint (2026-11-16)

- The full macOS local gate passed at **83.28%** statement coverage
  (`22,944 / 27,549`), up 53 covered statements from the recorded 83.09%
  checkpoint. Function coverage remained **98.16%** (`2,081 / 2,120`).
- Added isolated Milvus single/batch write tests using a generated large image,
  recording image storage, a fake Milvus client, and a local embedding server.
  Assertions verify uploaded image bytes and metadata, valid thumbnails,
  external URLs, generated/fallback vectors, content preservation, image
  reference limits, and exclusion of oversized inline image payloads.
- Covered successful writes, upload failures, embedding failures, and invalid
  image content. Milvus reached **80.37%** (`610 / 759`). Focused race tests
  and the full lint/build/coverage gate passed without external services.
- Advanced the Codecov project target from 94% to **95%**, preserving the
  daily one-point ratchet; patch coverage remains 80%.
- The previous checkpoint's workflows passed, with **82.67%** Linux coverage
  (`22,434 / 27,137`). Codecov still required an upload token. Verify this
  checkpoint's CI separately after the consolidated push.

### 83.5% checkpoint progress (2026-11-18)

- The full macOS coverage run reached **83.47%** statement coverage
  (`22,995 / 27,549`), up 51 covered statements from the recorded 83.28%
  checkpoint. Function coverage remains **98.16%** (`2,081 / 2,120`).
  Stopped here at the user's request; passing 83.5% is the next checkpoint.
- Added isolated health-command tests for default, explicit, cloud/local,
  empty, and multi-database selections, including JSON, details, and summary
  modes. Recording clients verify which databases are checked, and JSON
  assertions verify health and sorted collection names.
- Added document-display tests for multiple results, full and truncated text,
  JSON content, continued lookup after a missing ID, empty collections, list
  failures, and JSON serialization errors. Fixtures use no external services.
- Clear Supabase environment aliases inside the health fixtures so build and
  coverage scripts loading `.env` cannot add real databases to these tests.
- Focused race tests and the full lint/build/coverage gate passed.
- Advanced the Codecov project target from 95% to **96%**, preserving the
  daily one-point ratchet; patch coverage remains 80%.
- The previous checkpoint's workflows passed, with **82.85%** Linux coverage
  (`22,484 / 27,137`). Codecov still required an upload token. Verify this
  checkpoint's CI separately after the consolidated push.

### 83.75% checkpoint (2026-11-19)

- The full macOS coverage run reached **83.78%** statement coverage
  (`23,080 / 27,549`), up 85 covered statements from the recorded 83.47%
  checkpoint. Function coverage reached **98.21%** (`2,082 / 2,120`).
- Added schema and chunking suggestion tests with an isolated HTTP transport
  that returns recorded OpenAI completions. Assertions verify fixture-key
  authentication, prompt inputs, saved YAML values, Viper key fallback,
  display-only mode, invalid completions, empty samples, invalid globs, and
  output-write failures. Fixtures use temporary home and working directories
  and never call external APIs. Schema reached **96.88%** (`124 / 128`);
  chunking reached **96.91%** (`94 / 97`).
- Added doctor-command tests for a selected section without credentials,
  text/JSON output, fix mode, and missing configuration. Added generic and
  Weaviate document-listing tests with already-expired contexts, checking
  timeout guidance and pagination without waiting for a real timeout.
- Advanced the Codecov project target from 96% to **97%**, preserving the
  daily one-point ratchet; patch coverage remains 80%.
- Focused race tests and the full lint/build/coverage gate passed.
- The previous checkpoint's workflows passed, with **83.05%** Linux coverage
  (`22,538 / 27,137`). Codecov still required an upload token. Verify this
  checkpoint's CI separately after the consolidated push.

### 84% checkpoint (2026-11-21)

- The full macOS coverage run reached **84.02%** statement coverage
  (`23,148 / 27,549`), up 68 covered statements from the recorded 83.78%
  checkpoint. Function coverage reached **98.25%** (`2,083 / 2,120`).
- Added collection-list tests for default and explicit selections, cloud/local
  filters, empty selections, multi-database details/JSON, legacy JSON flags,
  and failed summaries. Recording factories verify adapter routing across
  Milvus, Supabase, MongoDB, Chroma, Qdrant, and Neo4j, including Qdrant
  collection counting. Collection command coverage reached **68.98%**
  (`627 / 909`). Supabase environment aliases are cleared in selection tests.
- Added document-count tests for six adapter types, verifying continued
  processing after a failed collection and clean JSON containing only
  successful counts. A multi-database document-list test verifies explicit
  default-type selection and pagination. Document command coverage reached
  **76.81%** (`921 / 1,199`).
- Exercised single-agent chain construction and execution against the existing
  local completion fixture, checking query/source prompts, final text output,
  and a JSON format override without external API access.
- Advanced the Codecov project target from 97% to **98%**, preserving the
  daily one-point ratchet; patch coverage remains 80%.
- Focused race tests and the full lint/build/coverage gate passed.
- The previous checkpoint's workflows passed, with **83.35%** Linux coverage
  (`22,620 / 27,137`). Codecov still required an upload token. Verify this
  checkpoint's CI separately after the consolidated push.

### 84.25% checkpoint (2026-11-22)

- The full macOS coverage run reached **84.27%** statement coverage
  (`23,216 / 27,549`), up 68 covered statements from the recorded 84.02%
  checkpoint. Function coverage reached **98.35%** (`2,085 / 2,120`).
- Added MongoDB semantic-search protocol tests using the driver's mock and a
  local embedding server. Assertions verify authentication, model/query inputs,
  generated vector-search stages, candidate/limit values, vectors, result
  metadata and scores, empty results, aggregation/decode failures, missing
  credentials, embedding failures, and dimension mismatches.
- Added MongoDB collection-listing tests for populated and empty collections,
  listing/count failures, and schema fallback. MongoDB reached **82.23%**
  (`324 / 394`) without a live database or credentials.
- Added MinIO/S3-compatible HTTP fixtures covering existing/new buckets,
  denied bucket checks, bucket creation and uploads, generated storage paths,
  exact image bytes, content type, standard/custom metadata, typed upload
  failures, and download round trips. Storage reached **93.88%** (`230 / 245`).
- Advanced the Codecov project target from 98% to **99%**, preserving the
  daily one-point ratchet; patch coverage remains 80%.
- Focused race tests and the full lint/build/coverage gate passed.
- The previous checkpoint's workflows passed, with **83.61%** Linux coverage
  (`22,689 / 27,137`). Codecov still required an upload token. Verify this
  checkpoint's CI separately after the consolidated push.

### 84.5% checkpoint (2026-11-23)

- The full macOS local gate passed at **84.51%** statement coverage
  (`23,282 / 27,549`), up 66 covered statements from 84.27%.
  Function coverage remains **98.35%** (`2,085 / 2,120`).
- Added OpenSearch and Elasticsearch semantic/hybrid search protocol tests
  verifying embedding authentication, query inputs, default/explicit limits,
  generated vectors, results, dimension mismatches, and embedding failures.
- Added agent deletion confirmation/cancellation tests, MinIO image metadata,
  existence/deletion checks, and MongoDB/Qdrant embedding-model dimension maps.
  Fixtures isolate filesystem and environment state and use local HTTP servers.
- Focused race tests and the full lint/build/coverage gate passed.
- Advanced the daily Codecov project target from 99% to **100%**; patch
  coverage remains 80%. This completes the percentage-point target ratchet.
- Previous checkpoint CI passed. Verify this checkpoint's CI after pushing.

### 84.75% checkpoint (2026-11-24)

- The full macOS local gate passed at **84.76%** statement coverage
  (`23,350 / 27,549`), up 68 covered statements from 84.51%.
  Function coverage remains **98.35%** (`2,085 / 2,120`).
- Added Neo4j semantic-search tests with a local embedding fixture, checking
  results, vector query parameters, default/explicit limits, missing keys,
  dimension mismatches, and embedding failures.
- Added Qdrant single/batch/update embedding tests using the existing client
  fixture, checking write payloads and preventing writes after embedding errors.
- Added configuration sync overwrite acceptance/cancellation tests for both
  `.env` and `config.yaml`, verifying destination contents and source preservation.
  Tests isolate home directories, working directories, environment, and input.
- Focused race tests and the full lint/build/coverage gate passed.
- Codecov project target remains capped at **100%** after the completed daily
  ratchet; patch coverage remains 80%. Verify this checkpoint's CI after pushing.

### 85% checkpoint (2026-11-25)

- The full macOS local gate passed at **85.04%** statement coverage
  (`23,427 / 27,549`), up 77 covered statements from 84.76%.
  Function coverage reached **98.44%** (`2,087 / 2,120`).
- Added Milvus semantic/hybrid search tests including keyword/vector fallback,
  and Neo4j single/batch/update embedding writes with failure handling.
- Added isolated Ollama discovery response tests, signed image URLs, custom
  storage metadata, Supabase local/REST-only initialization, and Qdrant
  environment/config address precedence. Fixtures use no external services.
- Focused race tests and the full lint/build/coverage gate passed.
- Codecov project target remains capped at 100%; patch coverage remains 80%.
  Verify this checkpoint's CI separately after pushing.

### 85.25% checkpoint (2026-11-29)

- The full macOS local gate passed at **85.26%** statement coverage
  (`23,489 / 27,549`), up 62 covered statements from 85.04%.
  Function coverage reached **98.49%** (`2,088 / 2,120`).
- Added command-agent MCP protocol tests for successful execution, transient
  failures, retry exhaustion, verbose output, and command timeouts. A local
  helper process handles protocol requests without executing real commands.
- Added Supabase semantic search tests for vector queries, dimension mismatches,
  embedding-failure content fallback, unavailable database fallback, and missing
  project URL rejection. Added model aliases and text log level formatting.
- Focused race tests and the full lint/build/coverage gate passed.
- Codecov project target remains capped at 100%; patch coverage remains 80%.
  Verify this checkpoint's CI separately after pushing.

### 85.5% checkpoint (2026-11-30)

- The full macOS local gate passed at **85.51%** statement coverage
  (`23,558 / 27,551`), up 69 covered statements from 85.26%, with two new
  production cleanup statements. Function coverage remains **98.49%**
  (`2,088 / 2,120`).
- Added isolated REPL batch startup and optional MCP protocol tests. Fixed
  resource cleanup when loading the batch query file fails: close the executor
  and optional MCP client before returning the error.
- Added direct Weaviate REST failure tests for malformed URLs, transport errors,
  unreadable response bodies, and server failures. Added fish completion
  generation/filesystem failures, agent-default overwrite decisions, and
  Docker/no-runtime fallback using temporary executable fixtures.
- Focused race tests and the full lint/build/coverage gate passed. Interactive
  readline startup was excluded from the new tests after exposing a dependency
  startup/close WaitGroup race; batch and MCP paths remain independently tested.
- Codecov project target remains capped at 100%; patch coverage remains 80%.
  Verify this checkpoint's CI separately after pushing.

### 85.75% checkpoint (2026-12-02)

- The full macOS local gate passed at **85.75%** statement coverage
  (`23,628 / 27,555`), up 70 covered statements from 85.51%, with four net
  new production statements. Function coverage remains **98.49%**
  (`2,088 / 2,120`).
- Added port-forward service alias/context/exit tests using a temporary kubectl
  fixture. Fixed cleanup after command exit by stopping signal notification and
  releasing the signal-waiting goroutine.
- Added agent command lifecycle tests and a local S3-compatible backup download
  fixture verifying storage prefix, destination, and downloaded bytes.
- Added global configuration creation, overwrite-decline preservation, and
  input-error tests using a temporary home directory.
- Focused race tests and the full lint/build/coverage gate passed.
- Codecov project target remains capped at 100%; patch coverage remains 80%.
  Verify this checkpoint's CI separately after pushing.

### 86% checkpoint (2026-12-04)

- The full macOS local gate passed at **86.01%** statement coverage
  (`23,701 / 27,555`), up 73 covered statements from 85.75%.
  Function coverage reached **98.54%** (`2,089 / 2,120`).
- Added local embedding-provider tests for Milvus single/batch writes and
  MongoDB/Neo4j semantic search. Temporary Python executable fixtures generate
  known vectors or controlled failures without downloading models. Assertions
  check persisted vector values, fallback vectors, search results, and errors.
- Added isolated stack ingestion tests for empty-source failures in single and
  all-collections modes, including aggregate failure reporting. Temporary
  kubectl and database factories avoid a live stack or external credentials.
- Focused race tests and the full lint/build/coverage gate passed.
- Codecov project target remains capped at 100%; patch coverage remains 80%.
  Verify this checkpoint's CI separately after pushing.

### Path from 77% to 80%

1. Raise low-coverage command packages, beginning with collection,
   configuration, document, stack, stats, and shared utility behavior.
2. Deepen adapter error and pagination coverage while preserving the new 50%
   package floor.
3. Deepen `pkg/config`, `pkg/evaluation`, `pkg/llm`, `pkg/pdf`, and `pkg/stack`
   around validation, cancellation, retries, and partial failures.

Recalculate the remaining statement count after every slice. Prefer behavior
and failure modes that protect users over tests written only to move the
aggregate percentage.

## Local Gate Diagnostics

`./lint.sh` locates installed Go tools in `GOBIN` (or the first `GOPATH/bin`)
so a missing shell PATH entry does not trigger repeated installs or silently
fall back to `go vet`. Race tests run with verbose output and a five-minute
per-package test timeout; failures stop the gate and preserve diagnostics.
A cold race-instrumented compilation can still take time before test output
appears; the test timeout does not bound compilation.

If a race test times out, inspect the printed goroutine stacks and reproduce
with `go test -race -v -count=1 -timeout=60s ./src/pkg/<package>`. In shutdown
code, never wait for a reader goroutine while holding a mutex that reader
needs to finish. MCP stderr capture has a deterministic regression test for
this lock ordering.

## Milestone Policy

For each daily slice:

1. Run focused tests while developing.
2. Commit each coherent package or behavior separately.
3. Run `./lint.sh && ./build.sh && ./test.sh --coverage` before the day's
   consolidated push.
4. Record the new statement and function baseline in this document.
5. Confirm Build, Test, Lint, and Security workflows are green on `main`.

After an achieved checkpoint is stable locally and on `main`, raise Codecov's
project target by one percentage point in a separate commit. Overshoot is
welcome, but beginning with Day 22 it does not authorize skipping the next
daily rung. Never lower the target or exclude meaningful production code to
make a gate pass. Keep patch coverage at 80% so new and changed behavior
remains well tested throughout the campaign.

## Long-Term Milestones

- **40%**: cover core orchestration happy paths and validation failures.
- **60%**: bring every supported vector database adapter above 50%.
- **80%**: close command and integration-boundary gaps without test-only
  production hooks or broad coverage exclusions.

Dependency validation always runs `go mod verify`, regardless of whether
`go-mod-outdated` is installed. For an explicit dependency update review, run
`go list -u -m -json all | go-mod-outdated -update -direct`. This optional
network-backed review is outside the local gate. Never invoke
`go-mod-outdated` without piped JSON: it waits for terminal input, while an
empty noninteractive input can misleadingly appear successful.

## Post-consolidation 85% checkpoint — 2026-12-06

- Full local lint/build/coverage gate passed at **85.42% statement coverage**
  (24,331 / 28,485), up from 84.36% (24,031 / 28,485). The production statement
  count is unchanged; 300 additional statements are exercised.
- Functions exercised: **98.07%** (2,136 / 2,178). Go does not report branch
  coverage.
- MCP server package coverage rose from **37.44% to 71.69%** (628 / 876).
  Tests assert database-boundary inputs, embedding metadata, pagination,
  document updates, complete batch validation before writes, backend failures,
  authenticated REST errors, health/degraded status, and metrics discovery.
- Fixtures use in-memory clients and HTTP recorders, with no external services
  or inherited credentials. Focused race tests and the standard local gate pass.
- Codecov's project target is already capped at 100%; retain that cap and the
  80% patch target. No production exclusions or coverage denominator changes.
