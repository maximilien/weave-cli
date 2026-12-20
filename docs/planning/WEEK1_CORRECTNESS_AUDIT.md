# Week 1 correctness and ingestion audit

Updated 2026-12-07. Scope: backup correctness, real RAG-chain execution, and
acceptance review for ingestion issues #38/#64. This records observed outcomes
separately from remaining validation; it is not a claim that Week 1 or those
issues are complete.

## Backup: observed and fixed

A local Weaviate HTTP fixture drives the real `backup create`, validation, and
`backup restore` functions. Before the fix, an otherwise valid backup contained
`listing preview` instead of the full stored content. Reading and restoring
vectors also crossed paths that omitted them.

Changes:

- Weaviate backup export retrieves full objects, including explicitly requested
  vectors. Lightweight interactive listings remain unchanged. The export path
  makes an additional object request per document.
- Restore preserves embeddings in adapter conversion and the enhanced REST
  create payload. Tests check IDs, distinct text/content, metadata, image data,
  vector values, and the restored request content for the fixture.
- Create refuses missing IDs/vectors, duplicate exported IDs, inconsistent
  dimensions, and non-positive batch sizes before writing an incomplete backup.
- Compression options are independent: default compression follows `--compress`;
  `--no-compress` disables it. They previously shared one boolean, so registration
  overwrote the default and the negative flag could enable compression.
- Readers detect gzip content independently of the filename and read through EOF
  to catch corrupt/truncated trailers and appended JSON/data.
- Restore validates the decoded backup before loading the target or honoring
  overwrite, preventing malformed backups from triggering deletion first.

Evidence: `src/cmd/backup/weaviate_roundtrip_test.go` and
`src/pkg/backup/integrity_test.go`, plus existing backup and Weaviate adapter
suites, pass with the race detector. Plain and compressed round trips are tested;
a missing-vector export writes no output file. An invalid overwrite restore is
rejected before database configuration is loaded.

### Still open

- [#59](https://github.com/maximilien/weave-cli/issues/59) describes an original
  cloud demo failure without an error or backup artifact. The local defects
  above are confirmed, but the exact original cloud incident remains unverified.
  Keep the issue open until a representative demo/production backup is checked.
- Use the actual output filename printed by create; compressed output can add
  `.gz`. No cloud credentials or live production collections were used here.
- Full custom-schema fidelity, named/multiple vectors, cross-backend round trips,
  concurrent source changes, atomic output replacement, and storage write/close
  failures need their own acceptance checks. A standard single-vector fixture
  does not establish those guarantees.

## RAG chains: observed and fixed

A three-agent chain using real `RAGAgent` instances and a local OpenAI-compatible
completion endpoint made only one completion call before the fix: later agents
received `RAGOutput` while expecting `RAGInput`.

The optional chain input adapter now retains the original question/retrieval
results and supplies the previous answer as context. Generic agent output
passing is preserved; `PassContext=false` continues to give independent original
inputs. RAG input is not mutated. Cancellation/deadlines stop the chain rather
than returning an earlier success.

Evidence: `src/pkg/agents/rag_chain_protocol_test.go` verifies three actual HTTP
completion requests, original question/source preservation, successive answers,
independent execution, fail-fast versus continue behavior, cancellation before
execution and after one completion, and expired deadlines. Full agent and
focused protocol tests pass with the race detector.

`FailFast=false` intentionally permits partial success; errors remain in
`AllOutputs`. Further CLI presentation of partial chain failures and live model
quality are separate checks, not established by deterministic protocol tests.

## Ingestion acceptance matrix

Audit evidence comes from `src/cmd/document/batch.go`, `src/cmd/stack/ingest.go`,
`src/pkg/stack/ingest.go`, and `src/pkg/stack/checkpoint.go`. Existing batch,
ingestion, resume, checkpoint, and restart tests pass with the race detector.
These tests validate implemented paths, not every production acceptance item.

| Requirement | Observed implementation | Remaining scope |
| --- | --- | --- |
| Multi-file ingestion | `docs create` glob handling; `docs batch --directory`; stack ingestion | Reconcile entrypoints; proposed `docs create-batch` is not a current alias |
| Retry/backoff | Batch `--retry` with increasing sleep; stack `--max-retries` with restart behavior | Configurable retry delay, cancellation, and chunk-level duplicate safety |
| Resume/checkpoints | Batch `.processed` sidecars; stack `--resume-from`, `--checkpoint-file`, `--checkpoint-every` | Bind state to destination/config/source identity; unify semantics |
| Deduplication | Successful sidecars and completed path lists skip files | Backend-backed `--skip-existing` is not wired in batch; detect changed files and partial retries |
| Reporting | Batch JSON/CSV output and exit categories; stack console reports | Batch temporary processing report is never populated; verify accurate chunk/image counts and partial failures |
| Per-file delay | Fixed retry/restart sleeps | Requested configurable between-file `--delay` absent |
| Structured log/checkpoint flags | Stack has a checkpoint path; batch has reports | Proposed batch `--log-file` / `--checkpoint-file` interface absent |
| Dry run/pre-insert validation | File discovery and local checks | Requested stack `--dry-run` / `--validate` interface absent |
| JSON/YAML report export | Batch JSON stdout and CSV report | Requested stack `--report` export and YAML output absent |
| Image collection creation | Backend-specific ingestion behavior | Verify and standardize explicit image-target preflight; do not infer automatic creation from the flag alone |
| Live status | In-process progress and persisted state primitives | `docs status` / watch mode in #39 remains unimplemented |

## Recommended implementation order

1. **ING-01: scope resume state.** Validate collection, backend/config identity,
   embedding settings, and source fingerprint before skipping. Batch sidecars
   currently store no destination; stack loads checkpoints without checking the
   saved collection. Test reuse against another target and changed source files.
2. **ING-02: make completion/reporting truthful.** Feed actual processing results
   into batch counts; a newly allocated `tempReport` currently remains empty.
   Preserve partial chunk/image failures in exit codes and resume decisions.
3. **ING-03: durable checkpoints.** Use atomic checkpoint replacement and surface
   save failures according to an explicit policy. Stack uses `os.WriteFile` and
   several save failures are warnings or ignored; interrupted writes can break
   future resume.
4. **ING-04: idempotent retries and cancellation.** Prevent duplicate chunks after
   partially successful writes. Batch starts with `context.Background()` and
   sleeps during retries; use command cancellation and interruptible waits.
5. **ING-05: finish the requested interface.** Reconcile #38/#64 flag names and
   entrypoints, add validation/dry-run and accurate report export, then build live
   status/watch on reliable persisted state.

For each slice, first add a minimal regression fixture, then implement and run
focused race tests, the standard local gate, and relevant service integration
lanes. Do not close broad issues because a related primitive exists.

## Next validation

- Check the original #59 artifact/error or a representative demo run with an
  explicitly selected backend before declaring the cloud report resolved.
- Demonstrate interruption/resume and partial-write retries with observable
  document counts/content, including another destination and changed files.
- Reconcile issue acceptance criteria using the matrix above; #38/#64 stay open.
- Keep the year-end sequencing in [the plan](../PLAN.md); update observed outcomes
  after the full gate and CI checks, with their measured coverage totals.

## Local validation result

The final `./lint.sh`, `./build.sh`, and `./test.sh --coverage` gate passed on
2026-12-07 at **85.45% statement coverage** (24,394 / 28,548). The vulnerability
scan reported no affected code. Focused backup, Weaviate, agent, and ingestion
race suites passed.

The Weaviate integration script was run from an isolated directory/environment
without sourcing the developer's `.env`; it explicitly skipped because cloud
credentials were not configured. No live-cloud integration success is claimed.
CI for these new commits must be checked after the consolidated push.

## December 14 follow-up: stack checkpoint identity

Stack checkpoints now record a SHA-256 identity of collection, cluster/context,
local endpoint, source root, ingestion type, model, chunk size, and sorted source
paths/content. Resume validates this identity before filtering completed files.
Changed inputs and legacy checkpoints without identity fail closed; use a new
`--checkpoint-file` only after reconciling already inserted documents. Hashing
reads all source files before resume, adding I/O proportional to source size.

This does not establish idempotent writes, handle sources changing after the
preflight hash, or protect batch `.processed` sidecars. Those remain ING-01/04
follow-up scope. Kubernetes context names do not detect a context retargeted
to a different cluster; stable server identity remains further work.

## December 15 follow-up: batch sidecar identity

Batch `.processed` files now include a digest of the absolute source path and
content, database configuration, collection, chunk size, and image settings.
Only matching successful sidecars skip files. Matching failed statuses remain
retryable. Legacy, corrupt, unreadable, or mismatched sidecars stop preflight;
reconcile existing documents before explicitly using `--force-reprocess`. No
connection settings or credentials are stored in the new identity field.
Configuration changes, including credential rotation, conservatively invalidate
state. Source hashing adds a full read before skipping or processing each file.

This does not establish partial-write idempotency, protect against concurrent
source changes, or repair the empty batch processing report. Those remain
ING-02/04 work. Sidecar writes are not yet atomic.

## December 15 follow-up: batch write reporting

Batch now supplies its processing report to generic ingestion. A client wrapper
records each backend text/image write outcome, including errors, and batch
reports successful writes separately from failed attempts. Partial backend
failures cannot produce a successful batch sidecar. Successful partial writes
stop automatic retries; their failed sidecars require reconciliation before
`--force-reprocess`. Failures with no successful writes retain existing retries.

These are backend write outcomes, not extraction counts: images intentionally
not sent to a collection are not counted as inserted. This does not establish
exactly-once writes after an ambiguous backend error, crash, or source mutation.
Legacy CLI callers without a report retain existing partial-success semantics.

Reporting validation: build and unit coverage passed at **85.35% statement
coverage** (24,453 / 28,650), versus the preceding 85.39%. No live backend
or cloud ingestion success is claimed by these fixture-based checks.

## December 16 follow-up: atomic ingestion state replacement

Stack checkpoint and batch sidecar saves now write a temporary file beside the
destination, sync and close it, then rename it into place. Failures before the
rename preserve the previous destination and remove the temporary file on normal
error returns. Existing permissions are retained; new files keep the existing
0644 default. Checkpoint timestamps advance only after a successful save.

Readers see a complete old or new file on filesystems supporting atomic rename.
This does not provide directory-entry durability across power loss, serialize
concurrent writers, or make database writes transactional with state saves. A
process killed before cleanup can leave an unused temporary file. Save-failure
handling at ingestion call sites remains separate follow-up scope.

## December 18 follow-up: explicit state-save failures

Stack ingestion returns an error immediately when periodic or final checkpoint
saves fail. On file-abort paths, errors include both the ingestion failure and
the checkpoint failure. Batch persists status before aggregating or displaying
the file outcome; a sidecar save failure marks the file failed, preserves its
confirmed write counts, and contributes to the existing nonzero exit policy.
Prior backend failures remain visible alongside persistence errors. A save
failure does not trigger another ingestion attempt. Other queued batch files
continue under the existing worker policy.

Database writes can precede a failed save. Reconcile destination contents before
retrying; atomic file replacement cannot make database writes and state files
transactional. A failed save cannot itself persist that warning, so a later run
may have only older or missing state. Exactly-once recovery remains open.

## December 19 follow-up: ingestion cancellation

Batch and stack commands propagate caller cancellation and Ctrl-C. Batch workers
stop starting queued files, retries use interruptible waits, and canceled runs
return nonzero status even after earlier successes. Stack ingestion propagates
context through restart batches, automatic retries, kubectl rollout and port
forward processes, readiness waits, and persistence polling. Legacy library
entrypoints retain background-context defaults.

Completed database writes are not rolled back. Queued, unstarted files receive
no new sidecar. Checkpoints retain their most recent successful save; cancellation
does not guarantee a final flush. Source hashing, native PDF/OCR extraction, and
third-party calls that ignore context may delay cancellation until they return.
Reconcile partial writes before resuming. Exactly-once ingestion remains open.
