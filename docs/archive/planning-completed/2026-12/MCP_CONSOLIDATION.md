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
security fixes. The legacy JSON-RPC route `/mcp/v1/rpc` and REST tool routes are now exposed
under the same authentication, origin, and localhost Host policy.
Existing tool names and handler behavior are carried forward. The HTTP migration
section below explains authentication and deployment options.
Existing `weave mcp list/call/test` client commands are preserved.

## Migration completion

1. Completed: stdio clients accept literal executable arguments; REPL/executor
   self-launch `weave mcp serve` unless an explicit path overrides it. Config
   and environment file paths are made absolute before forwarding to the child.
   The legacy `config update --weave-mcp` flag now displays migration guidance
   and performs no download.
2. Completed: legacy JSON-RPC and REST routes, bearer authentication,
   TLS certificate/key options, and CLI client authentication. Legacy client
   handshake/discovery/call tests pass alongside SDK transport tests.
3. Completed: v0.17.0 published with five platform binaries and checksums. All
   checksums verified; downloaded macOS arm64 stdio and authenticated HTTP
   smoke tests passed.
4. Completed: release notes include migration instructions and compatibility
   changes. `weave mcp serve` is the canonical interface.
5. Completed: weave-mcp's README, description, homepage, and latest release
   notice point here. The repository is archived; history, tags, and releases
   are preserved.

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

## HTTP migration

```sh
# Both modern /mcp and legacy /mcp/v1/rpc plus REST routes
weave mcp serve --transport http --listen 127.0.0.1:8030

# Token value stays in the environment, not in command-line arguments
weave mcp serve --transport http --listen 127.0.0.1:8030 --auth-token-env MCP_AUTH_TOKEN
weave mcp list --server http://127.0.0.1:8030 --client-token-env MCP_AUTH_TOKEN

# TLS is enabled when both files are supplied
weave mcp serve --transport http --tls-cert server.crt --tls-key server.key
```

Use `--listen host:port` instead of the old server's separate host/port flags.
Non-loopback listeners require a token environment variable. Browser cross-origin
requests are rejected by default; the old wildcard CORS default is intentionally
not carried forward. Use a TLS/reverse-proxy deployment policy for remote access;
the old automatic HTTP-to-HTTPS redirect option is not part of this command.

## Archive checklist

- [x] Source HEAD checked against imported snapshot; all 31 tool names match.
- [x] Server lives here and shares current database/configuration packages.
- [x] REPL self-launch and explicit external overrides verified.
- [x] Legacy CLI HTTP handshake, discovery, calls, and authentication tested.
- [x] Modern SDK stdio and HTTP transport tests pass.
- [x] Import formatting is clean.
- [x] Consolidated release published with platform binaries and checksums.
- [x] Release/CI validation completed with overall statement coverage >=80%.
- [x] weave-mcp README/description/release notice points users here.
- [x] Archive weave-mcp only after the preceding checks; preserve its history.

## HTTP and import cleanup validation

The full lint/build/coverage gate passed at **84.36% statement coverage**
(24,031 / 28,485), above the 80% floor. Import checks and the vulnerability
scan passed. A built-binary HTTP smoke test rejected unauthenticated requests,
accepted authenticated health checks, and completed legacy CLI discovery of
all 31 tools. Startup fixtures clear tracing credentials so local `.env` values
cannot trigger external telemetry during unit tests.

## Release and retirement verification

[v0.17.0](https://github.com/maximilien/weave-cli/releases/tag/v0.17.0) was
published from `36c23b8b4fbf7dd9e3784e50a1b2ae568bebab7c` on 2026-12-05.
Build, Test, Lint, Security, and Release workflows all passed for that commit.
Linux CI statement coverage is **84.03%** (23,589 / 28,073); the local macOS
measurement remains **84.36%**. Both exceed the 80% floor.

All five published binary checksums matched. The published macOS arm64 binary
passed version, MCP initialization, discovery of 31 tools, tool invocation,
unauthenticated HTTP rejection, authenticated health, and legacy HTTP CLI
discovery checks. Other platform binaries were built by CI and checksum-verified;
they were not executed locally.

The old repository's migration notice is commit `4dc66e0`. GitHub confirmed
`isArchived: true` after its README, description, homepage, and latest release
notice were updated. New MCP issues, fixes, and features belong in weave-cli.
