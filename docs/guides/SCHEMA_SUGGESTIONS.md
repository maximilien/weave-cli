# Reviewing and refining schema suggestions

```bash
weave schema suggest ./samples --collection articles --interactive \
  --requirements "Preserve article dates" --output articles-suggestion.yaml
```

Review the suggestion, then enter additional requirements at the refinement
prompt. Each response triggers another analysis using the current schema and
accumulated requirements. Enter a blank line, or end input, to accept the latest
suggestion. A session permits at most five refinement rounds. Each round can
incur another model request. The output file is written after refinement; a
model failure returns an error before saving. The explicit `--collection` name
is retained even if the model proposes another name.

The saved YAML is a schema recommendation in Weave's analysis format.
`--vdb` informs analysis; it does not select a configured database.

## Create a Weaviate collection

```bash
weave schema suggest ./samples --collection Articles --vdb weaviate \
  --apply --apply-config ./config.yaml --apply-database weaviate-local
```

Application requires an explicit configuration file and an exact database name;
no default or shortcut target is selected. Only Weaviate cloud/local entries
with HTTP(S) URLs are supported. After analysis and optional refinement, the
command validates the supported schema subset, checks the collection is absent,
and previews the mapped request. Type the exact collection name to confirm.
Blank or a different answer cancels. Existing collections are never updated
or deleted. A concurrent create is left to the backend to reject.

Supported types are text, int, number, boolean, date, uuid and their arrays;
string/float/bool aliases are mapped. Searchable indexing is supported for text;
filterable indexing and field descriptions are preserved. Custom indexes,
required constraints, schema metadata, nested/object fields, and unsupported
metrics are rejected. Collection names must begin uppercase; field names must
begin lowercase, and duplicate or reserved names are rejected.

Collections use HNSW with cosine, dot, or squared-L2 distance and
`vectorizer: none`. You must supply compatible vectors yourself. The suggested
vector dimension is shown in the preview but is not enforced by this schema.
See [Weaviate collection definitions](https://docs.weaviate.io/weaviate/config-refs/collections)
and [inverted indexes](https://docs.weaviate.io/weaviate/config-refs/indexing/inverted-index).

The configured API key is sent as a bearer token. Redirects are rejected.
Preflight, cancellation, and create failures return errors. If creation fails
or the connection drops after a write, inspect the destination before retrying.
An optional suggestion file is saved before application, so it can remain even
if application is canceled or rejected. Other backend migrations and updates
to existing collections remain unsupported.
