# Built-in MCP server

Use weave-cli v0.17.0 or later. The server shares CLI configuration and database
adapters; a separate weave-mcp executable is unnecessary.

## Stdio for local agents

Configure the client to launch an absolute binary path with literal arguments:

```json
{
  "mcpServers": {
    "weave": {
      "command": "/absolute/path/to/weave",
      "args": [
        "--config", "/absolute/path/to/config.yaml",
        "--env", "/absolute/path/to/.env",
        "--vector-db-type", "weaviate-local",
        "mcp", "serve"
      ]
    }
  }
}
```

This is an example for clients accepting `mcpServers` JSON. Use the agent's native
MCP configuration format when it differs; do not overwrite other server entries.
`mcp serve` defaults to stdio. Keep stdout dedicated to MCP messages; logs belong
on stderr. A foreground stdio server waits for a protocol client, so silence
alone does not mean it failed. Let the client own its subprocess lifecycle.

Discover tools and input schemas through the connected client. The initial
consolidated catalog has 31 tools, but use the installed server's discovery
rather than hardcoding names or argument shapes. CLI database shorthand flags
are not interchangeable with MCP tool arguments.

## HTTP when requested

```bash
weave --config /absolute/path/to/config.yaml --vector-db-type weaviate-local mcp serve \
  --transport http --listen 127.0.0.1:8030 --auth-token-env MCP_AUTH_TOKEN
```

The named environment variable must already contain a token. Do not put a token
literal in the command line. Modern Streamable HTTP uses `http://127.0.0.1:8030/mcp`.
Legacy JSON-RPC uses `/mcp/v1/rpc`; legacy REST routes are also available.

The CLI's legacy HTTP client takes the base URL:

```bash
weave mcp list --server http://127.0.0.1:8030 --client-token-env MCP_AUTH_TOKEN --output json
```

Non-loopback listeners require a token. TLS requires both `--tls-cert` and
`--tls-key`. Keep the loopback default unless remote access is requested, and use
TLS for remote traffic. Browser cross-origin requests are rejected by default.

## Diagnose setup

- Check the executable version, literal args, absolute config/env paths, and the
  selected backend; then inspect stderr with secrets redacted.
- Match transport and URL: stdio has no HTTP port; modern HTTP clients use `/mcp`.
- Distinguish an HTTP authentication failure from a backend credential failure.
- The weave REPL self-launches this same binary. An explicit executor path or
  `WEAVE_MCP_STDIO_PATH` overrides that default; remove an obsolete override only
  when switching the user's setup to the built-in server.

See the [migration guide](https://github.com/maximilien/weave-cli/blob/main/docs/MCP_CONSOLIDATION.md)
for compatibility and deployment details.
