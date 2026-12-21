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

The result is a schema recommendation in Weave's analysis format. It is not a
validated backend migration or a guarantee that every suggested field/index is
supported. `--vdb` informs analysis; it does not select a configured database.
Automatic application is unavailable: `--apply` returns an error before reading
samples or making model/database requests. Omit that flag to review and save a
suggestion. Backend mapping, target selection, confirmation, and end-to-end
application validation remain follow-up work. No database schema is changed by
this command.
