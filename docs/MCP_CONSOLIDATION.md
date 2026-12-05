# MCP consolidation into weave-cli

## Direction

Maintain one repository and one versioned `weave` binary. The ordinary CLI stays
its default interface; `weave mcp serve` starts an MCP server. Prefer subcommands
over a second `-cli` mode: existing CLI invocations remain unchanged.

The first migration step imports the MIT-licensed server and handlers from
`maximilien/weave-mcp` into `src/pkg/mcpserver`, using weave-cli's configuration,
database factories, agents, metrics, and embedding code. Source snapshot: `3db14e7ee952e461215f2d51e47e5f51448f6306`. Original copyright
headers are preserved. The MCP client package stays separate.

## First-step usage

```sh
# MCP stdio server (protocol on stdout; logging on stderr)
weave --config config.yaml mcp serve

# Streamable HTTP MCP at /mcp
weave --config config.yaml mcp serve --transport http --listen 127.0.0.1:8030
```

Example external client configuration:

```json
{"mcpServers":{"weave":{"command":"/absolute/path/to/weave","args":["--config","/absolute/path/to/config.yaml","mcp","serve"]}}}
```

The HTTP listener defaults to loopback and uses MCP SDK v1.4.1 with its HTTP
security fixes. Legacy HTTP routes are not exposed by the new command yet.
Existing tool names and handler behavior
are carried forward; this step does not claim HTTP authentication parity with
all legacy launch options. Do not expose it publicly without access controls.
Existing `weave mcp list/call/test` client commands are preserved.

## Remaining migration work

1. Completed: stdio clients accept literal executable arguments; REPL/executor
   self-launch `weave mcp serve` unless an explicit path overrides it. Config
   and environment file paths are made absolute before forwarding to the child.
   The legacy `config update --weave-mcp` flag now displays migration guidance
   and performs no download.
2. Migrate legacy HTTP JSON-RPC compatibility, server authentication and launch
   options, and the old repository's binary/integration test matrix. Verify
   clients that use the old HTTP routes separately from Streamable HTTP clients.
3. Replace separate weave-mcp download/update/setup flows and documentation;
   test fresh installs, source builds, and release binaries on all platforms.
4. Release the consolidated server with a migration guide and compatibility
   checks for existing configurations. Consider `--mcp` as an optional alias
   only if needed; `weave mcp serve` is the canonical interface.
5. Update weave-mcp's README, repository description, and release notice to point
   here. Archive it only after compatibility is validated and the replacement
   release is available. Do not delete its history, tags, or releases.

## Validation

Imported handler tests plus SDK in-memory handshake, tool discovery and tool
invocation tests run without external services. The standard local gate remains
`./lint.sh`, `./build.sh`, and `./test.sh --coverage`.

Initial migration validation: SDK discovery/invocation and imported handler tests
pass with the race detector. A built-binary stdio smoke test discovers 31 tools
and invokes `list_collections`. Overall statement coverage is now 84.28%
(23,970 / 28,440) after importing the server; the previous release's 86.01%
measurement applies to its smaller codebase. This is feature work, not a renewed
coverage target.

The initial migration passed the full lint/build/coverage gate and vulnerability
scan (no affected code), with SDK v1.4.1.

## Coverage requirement

Overall Go statement coverage must remain at or above **80%** throughout this
feature migration. Verify the full coverage profile before pushing each step;
protocol and self-launch tests must preserve the explicit external-binary path.

## Self-launch step validation

The REPL now self-launches the same executable as `weave mcp serve`, with
absolute config/environment paths and explicit database-type selection forwarded.
An explicit executor path or `WEAVE_MCP_STDIO_PATH` still wins. Generic stdio
client configuration accepts `args` as literal arguments, without a shell.

The full lint/build/coverage gate passed at **84.23% statement coverage**
(23,941 / 28,423), above the required 80% floor. Race tests cover self-launch
arguments, external overrides, and configuration behavior. A built-binary batch
REPL smoke test passed with the override absent, and the legacy install flag
returned built-in instructions without downloading anything.
