# MCP migration and compatibility

The consolidation shipped in v0.17.0; weave-mcp is archived. Use
`weave mcp serve` and follow the [agent quickstart](AGENT_QUICKSTART.md).
The completed implementation, validation, and retirement record is preserved
in the [December archive](archive/planning-completed/2026-12/MCP_CONSOLIDATION.md).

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
