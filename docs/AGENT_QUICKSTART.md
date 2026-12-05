# CLI, agent skill, and MCP quickstart

Weave CLI v0.18.0 brings the built-in MCP server and portable agent skill together
in one release. The old weave-mcp repository is archived.

| Interface | Use it for | Requires |
| --- | --- | --- |
| CLI | Direct database operations and shell automation | `weave` binary and database configuration |
| Skill | Teaching an agent Weave workflows and operation scope | Skill files and an agent supporting Agent Skills |
| MCP | Giving an agent callable database tools | `weave` binary, configuration, and an MCP client connection |

Use the skill with CLI access, MCP, or both. Installing a skill does not register
an MCP connection, install Weave, or supply database credentials.

## Install and verify the release

Download the binary for your platform and `checksums.txt` from the
[v0.18.0 release](https://github.com/maximilien/weave-cli/releases/tag/v0.18.0).
The same release includes `weave-cli-skill.zip`. Verify each downloaded file
against its entry in `checksums.txt` before executing or installing it.

For example, after downloading the macOS arm64 binary:

```bash
shasum -a 256 weave-darwin-arm64
# Compare with its checksums.txt entry, then:
chmod +x weave-darwin-arm64
./weave-darwin-arm64 --version
```

Use `sha256sum` on Linux or `Get-FileHash -Algorithm SHA256` on Windows.
Move the verified binary to a directory on your PATH as `weave` (`weave.exe` on
Windows). Release binaries omit native OCR and Chroma; see the
[source build instructions](../README.md#development) for those integrations.

## Use the CLI

Use existing config and env files; replace these paths and the database type.
Keep credentials in the environment or env file, and do not commit them.

```bash
weave --config /absolute/path/to/config.yaml --env /absolute/path/to/.env \
  --vector-db-type weaviate-local collection list --output json
weave --config /absolute/path/to/config.yaml --env /absolute/path/to/.env \
  --vector-db-type weaviate-local collection query MyDocs "search text" --top-k 5
```

Select the target explicitly: ordinary CLI commands can operate across configured
databases by default. For a new setup, follow the
[configuration guide](../README.md#configuration-options). Inspect command help
before writes; clearing documents and dropping a collection schema differ.

## Install and invoke the skill

Follow [skill installation](AGENT_SKILL.md) for ZIP, checkout, personal, and
project installation. In this checkout, discovery links already point to the
canonical skill files. Start a new agent session after installation.

- Codex: `$weave-cli List collections in my local Weaviate database.`
- Claude Code: `/weave-cli List collections in my local Weaviate database.`
- Other agents: install the full skill folder in their documented Agent Skills
  location and use their invocation syntax.

For ingestion, specify the database, collection, and source file, for example:
“Use Weave to ingest `/path/to/notes.txt` into `MyDocs` in local Weaviate,
then verify the document count.” The agent can use the CLI without MCP.

## Connect MCP in Codex

Merge this entry into your Codex `config.toml`, preserving existing settings.
Replace all paths and the database type with your setup:

```toml
[mcp_servers.weave]
command = "/absolute/path/to/weave"
args = [
  "--config", "/absolute/path/to/config.yaml",
  "--env", "/absolute/path/to/.env",
  "--vector-db-type", "weaviate-local",
  "mcp", "serve"
]
```

Start a new session and check that the Weave tools are available. Ask the agent
to list collections in the selected database before making changes.

## Connect MCP in Claude Code

Register a local stdio server (the default registration scope is local):

```bash
claude mcp add --transport stdio weave -- /absolute/path/to/weave \
  --config /absolute/path/to/config.yaml --env /absolute/path/to/.env \
  --vector-db-type weaviate-local mcp serve
claude mcp get weave
```

In Claude Code, use `/mcp` to inspect connection status. A successful registration
writes configuration; verify connection status before using tools. Preserve
other server entries and inspect an existing `weave` entry before replacing it.

Other clients can use the [stdio JSON example](../skills/weave-cli/references/mcp.md).
The client owns the stdio subprocess. Do not start a second foreground server
and expect the client to connect to it over a port.

## Use HTTP when needed

With `MCP_AUTH_TOKEN` already set to your chosen secret:

```bash
weave --config /absolute/path/to/config.yaml --env /absolute/path/to/.env \
  --vector-db-type weaviate-local mcp serve --transport http \
  --listen 127.0.0.1:8030 --auth-token-env MCP_AUTH_TOKEN
```

Keep that process running. Connect a modern Streamable HTTP MCP client to
`http://127.0.0.1:8030/mcp` and configure its bearer-token authentication.
The CLI's legacy HTTP client takes the base URL instead:

```bash
weave mcp list --server http://127.0.0.1:8030 \
  --client-token-env MCP_AUTH_TOKEN --output json
```

Non-loopback listeners require a token. For remote access use TLS: provide both
`--tls-cert` and `--tls-key`, or use a suitable TLS reverse proxy. The server
rejects browser cross-origin requests by default. Do not put token values in
command-line flags or shared config examples.

## Migrate and troubleshoot

- Replace standalone `weave-mcp` launch commands with `weave mcp serve`.
- Remove an obsolete `WEAVE_MCP_STDIO_PATH` override when switching the REPL to
  its built-in server. Explicit external overrides remain supported.
- Verify the executable version and absolute config/env paths when agents use a
  different working directory. Read stderr for stdio startup errors.
- Distinguish MCP authentication failures from database credential errors.
- Discover tool schemas from the connected server rather than guessing arguments.

See [MCP migration and compatibility](MCP_CONSOLIDATION.md) for legacy HTTP routes,
TLS changes, and retired standalone options. See the official
[Codex MCP guide](https://developers.openai.com/codex/mcp/) and
[Claude Code MCP guide](https://code.claude.com/docs/en/mcp) for client-specific
configuration scope and policies.
