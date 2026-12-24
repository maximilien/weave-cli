# Local Weaviate workflow smoke test

Run the CLI against a disposable local Weaviate, without cloud credentials or
paid model calls. The Python harness uses the standard library and creates
unique collections, then removes only those collections in a `finally` block.
Logs and synthetic backup artifacts remain in the printed temporary directory.
If the process is killed before cleanup, inspect its logs and remove only that
run's `WeaveSmoke...` collections or its disposable container.

```bash
./build.sh
podman run -d --name weave-workflow-smoke \
  -p 127.0.0.1:18080:8080 \
  -e AUTHENTICATION_ANONYMOUS_ACCESS_ENABLED=true \
  -e DEFAULT_VECTORIZER_MODULE=none \
  -e CLUSTER_HOSTNAME=weave-smoke \
  docker.io/semitechnologies/weaviate:1.41.3
# Wait for HTTP 200 before running the harness.
curl --fail http://127.0.0.1:18080/v1/.well-known/ready
python3 tools/smoke/weaviate.py --url http://127.0.0.1:18080
podman rm -f weave-workflow-smoke
```

Use an unused loopback port and a disposable container. The harness refuses
non-loopback URLs. It passes explicit config/env files, isolates HOME, and uses
a local recorded OpenAI-compatible schema response. Its `vectorizer: none`
collection receives deterministic three-dimensional vectors explicitly through
REST before export. This checks storage fidelity, not embedding generation,
model quality, or semantic relevance. The environment override is confined to
child CLI processes; existing developer configuration is not modified.

## Assertions

- Reviewed schema application creates the explicit collection; an existing
  destination is rejected.
- Text batch ingestion produces six chunks, saved status reports completion,
  watch emits snapshots and exits on Ctrl-C, and a repeat run preserves IDs.
- A synthetic text-only PDF produces one document with extracted content.
- A 40-file batch is interrupted after a successful sidecar appears. Queued
  work stops and the command fails. The harness explicitly deletes any writes
  for incomplete files, removes their sidecars, and resumes. Completed file IDs
  remain; every source has exactly two chunks afterward.
- Standalone image batch ingestion returns an error without writing documents.
  This is a recorded compatibility gap, not an image ingestion success.
- Gzip and plain backup/create/validate/restore preserve all 87 document IDs,
  complete native properties, and vectors in new collections.
- Truncated backup validation and overwrite restore fail; source objects remain
  identical after the rejected restore.

Cancellation reconciliation is deliberately visible: the database and local
sidecar are not one transaction. A successful server write may precede a
canceled response or missing sidecar. Do not replay a partially written file blindly.
The harness bounds listings to fewer than 100 objects and fails if exceeded.
It does not validate stack checkpoint orchestration or cloud recovery.

## Observed December 24, 2026

Passed against local Weaviate **1.41.3**, image digest
`sha256:e300d41faf1cff599b567b3120c658a5bb7edc7eef8334951316cafb2ae814c2`,
using the source CLI on macOS arm64 with native PDF/OCR dependencies available.
The run found and verified fixes for missing root CLI status registration and
loss of additional top-level PDF properties during restore. The complete local
gate (`./lint.sh`, `./build.sh`, `./test.sh --coverage`) passed. Statement
coverage was **85.23%** (24,744 / 29,031), versus the preceding 85.24% baseline.

New backups retain a `weaviate_properties` object alongside portable
document fields. Current Weaviate restore uses that complete snapshot. Older
backups still use their portable fields; missing original properties cannot be recovered.
Older CLI readers ignore the new field and cannot guarantee full fidelity.
Restoring a native-property backup to another backend is rejected before client
creation or destructive work; explicit property mapping remains future work.

The original cloud demo incident in issue #59 remains unverified. This local
result does not establish cloud, S3/MinIO, image ingestion, or production
recovery readiness.
