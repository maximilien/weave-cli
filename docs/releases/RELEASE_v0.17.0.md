# Weave CLI v0.17.0 — Built-in MCP Server

Weave CLI now includes the MCP server previously maintained in weave-mcp.
Use one repository and one versioned `weave` binary for CLI and MCP operations.

## Migration

Replace the external `weave-mcp` executable with:

```sh
weave --config /absolute/path/to/config.yaml mcp serve
```

For MCP clients:

```json
{"mcpServers":{"weave":{"command":"/absolute/path/to/weave","args":["--config","/absolute/path/to/config.yaml","mcp","serve"]}}}
```

The REPL/executor self-launch the built-in server by default. Remove
`WEAVE_MCP_STDIO_PATH` to use that default; explicit external paths remain supported.
The legacy `config update --weave-mcp` flag displays migration guidance instead
of downloading a separate server.

All 31 tool names are preserved. HTTP provides modern Streamable HTTP at `/mcp`,
legacy JSON-RPC at `/mcp/v1/rpc`, and legacy REST tool routes. Use `--listen
host:port` instead of separate host/port flags. Bearer authentication uses
`--auth-token-env TOKEN_ENV_NAME`; CLI clients use `--client-token-env TOKEN_ENV_NAME`.
TLS uses `--tls-cert` and `--tls-key`. Non-loopback listeners require a token.
Cross-origin requests are rejected by default; automatic HTTP-to-HTTPS redirects
and the old wildcard CORS default are not carried forward.

See the [migration guide](https://github.com/maximilien/weave-cli/blob/main/docs/MCP_CONSOLIDATION.md)
for configuration and compatibility details. New MCP features and fixes belong
in weave-cli; weave-mcp will be archived after replacement release verification.

## Validation

The full local lint/build/coverage gate and vulnerability scan passed.
Overall Go statement coverage is **84.36%** (24,031 / 28,485), above the 80% floor.
Protocol, handler, self-launch, and authenticated HTTP compatibility tests pass.
The built server discovers all 31 tools through the legacy HTTP CLI client.
Import formatting is clean, and startup fixtures isolate tracing credentials.

## Downloads

Binaries cover Linux amd64/arm64, macOS amd64/arm64, and Windows amd64.
Verify downloads with `checksums.txt`. Release binaries omit native OCR and
Chroma support; use a source build for those integrations.
