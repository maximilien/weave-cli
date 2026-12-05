# CLI workflows

Check the installed subcommand's `--help` for available flags. The examples below
use a shell array to preserve paths containing spaces; replace the config/env
paths and database type with the user's existing configuration. For shells
without arrays, pass the same flags directly.

```bash
weave_cmd=(weave --config /absolute/path/to/config.yaml --env /absolute/path/to/.env --vector-db-type weaviate-local)
```

## Inspect before changing data

```bash
"${weave_cmd[@]}" health check
"${weave_cmd[@]}" collection list --output json
"${weave_cmd[@]}" collection show MyDocs
"${weave_cmd[@]}" document list MyDocs --limit 5 --output json
"${weave_cmd[@]}" document count MyDocs
```

`weave config list` discovers configured databases. Use `weave doctor` for deeper
setup diagnostics when needed. `weave doctor --fix`, configuration creation,
and configuration updates can change state; use them within the user's scope.
Avoid pasting configuration or verbose diagnostic output without checking for
secrets. Do not run interactive setup when existing configuration is sufficient.

## Create and ingest

For an authorized new text collection and a specific source file:

```bash
"${weave_cmd[@]}" collection create MyDocs --text
"${weave_cmd[@]}" document create MyDocs /absolute/path/to/document.txt
"${weave_cmd[@]}" document count MyDocs
```

Inspect an existing collection's schema and embedding model before ingestion.
Text, image, and PDF handling differ. Check `document create --help` for chunking,
image extraction, batch processing, and storage options. Quoted globs can ingest
many files; establish the intended file set first. Ingestion and embedding calls
may use paid providers. Preserve the user's model and storage choices.

Published binaries omit native OCR and Chroma; these integrations need a source
build with its documented prerequisites. Do not infer that an unsupported
integration means the user's database is empty.

## Search and RAG

```bash
"${weave_cmd[@]}" collection query MyDocs "search text" --top-k 5 --output json
"${weave_cmd[@]}" collection query MyDocs "exact keywords" --bm25 --top-k 5
"${weave_cmd[@]}" collection query MyDocs "question" --agent rag-agent --top-k 5
```

Semantic queries must use a compatible embedding model. BM25, hybrid, image,
and named-vector support depend on the backend and schema. Discover available
agents with `weave agents --help`; do not assume custom agents exist. Progress
output can change JSON into a stream; omit `--progress` for single-result parsing.

## Deletion semantics

These similarly named commands have materially different scopes:

| Command | Effect |
| --- | --- |
| `document delete COLLECTION ID...` | Delete selected documents. |
| `document delete-all COLLECTION` | Delete every document in that collection. |
| `collection delete COLLECTION` | Clear collection documents; retain schema. |
| `collection delete-all` | Clear documents across selected database collections. |
| `collection delete-schema COLLECTION` | Drop the collection schema. |

Read `--help`, identify the selected database and collection, and apply the
user's authorization before deletion. Backups and restores have their own scope
and overwrite behavior: inspect `weave backup --help` rather than guessing flags.

More commands: [Weave CLI documentation](https://github.com/maximilien/weave-cli/tree/main/docs).
