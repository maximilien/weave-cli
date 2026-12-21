# Structured benchmark output

```bash
weave eval benchmark --agents rag-agent,qa-agent --dataset baseline \
  --output-format json --output comparison.json > stdout.json
weave eval benchmark --agents rag-agent,qa-agent --dataset baseline \
  --output-format yaml --output comparison.yaml > stdout.yaml
```

JSON and YAML use the same fields: `dataset_name`, `collection`, and `results`.
Each result has `agent_name`, `run_id`, `summary`, and optional `opik` metadata.
Summary fields preserve the evaluation metrics, counts, times, and scores.
Progress, provider fallback warnings, and file-save notices go to stderr.
The saved JSON/YAML report matches stdout. The format flag selects encoding;
the filename extension does not override it. Table/CSV display and the legacy
JSON file fallback for those display formats remain supported.

An agent that fails to load/run is skipped with an error message on stderr.
Individual failed evaluation cases remain in that agent's summary. This change
does not redefine benchmark pass/fail policy: a report can contain failing cases
or omit an unavailable agent. Inspect counts and stderr when assessing results.
Invalid formats and encoding/directory/file-write failures return command errors.
Existing output files are only opened after successful encoding, but report file
replacement is not atomic.
