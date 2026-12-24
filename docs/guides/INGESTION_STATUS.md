# Saved ingestion status

Inspect saved progress without database credentials or network access:

```bash
weave docs status --checkpoint-file .weave-ingest-checkpoint
weave docs status --directory ./documents --json
weave docs status --checkpoint-file .weave-ingest-checkpoint --watch
weave docs status --directory ./documents --watch --interval 2s --json
```

Choose exactly one input. Stack mode reads a checkpoint's collection, saved
completion/failure/pending counts, and last-save timestamp. Counts reflect stored
entries; historical failures may overlap completed files. Batch mode reads only
immediate `.processed` sidecars in the selected directory. Its pending count is
unknown because sidecars do not describe the full job. Select each nested source
directory separately. Batch sidecars can represent different destinations; this
command aggregates them without inferring a collection from their identity hash.

Output describes persisted evidence. Process liveness is always `unknown`:
a checkpoint or sidecar cannot prove whether ingestion is currently running,
finished, or interrupted. Missing progress after a crash/save failure is not
reconstructed. Status does not validate resume identities or reconcile database
contents. Legacy state can be inspected even when resume rejects it.

Watch rereads state each interval and stops on Ctrl-C or caller cancellation.
With `--json`, it emits one JSON object per line. Read/parse/output failures stop
watch with an error. The minimum interval is 100ms. Each state file is limited to
8 MiB, directory scans to 10,000 immediate entries, and output to summary counts.
Reading sidecars is not a transaction across files; watch can observe updates
made at different moments. No state files or database documents are modified.

For an end-to-end local database check, see the
[Weaviate workflow smoke test](../tests/WEAVIATE_LIVE_SMOKE.md).
