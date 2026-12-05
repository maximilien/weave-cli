# Weave CLI v0.18.0 — MCP and Agent Skill

One repository and one `weave` binary now support direct CLI operations, a
built-in MCP server, and reusable guidance for coding agents.

## Included

- Portable `weave-cli` Agent Skill for database inspection, ingestion, search/RAG,
  and MCP setup, with shared discovery links for Codex and Claude Code.
- Downloadable `weave-cli-skill.zip`, included in `checksums.txt` alongside all
  five Linux, macOS, and Windows binaries. Other Agent Skills-compatible agents
  can install the same portable folder using their documented discovery path.
- Built-in MCP from v0.17.0: 31 tools, stdio, modern HTTP, legacy HTTP
  compatibility, bearer authentication, and TLS. REPL/executor self-launch the
  built-in server; explicit external overrides remain supported.
- End-to-end CLI, skill, and MCP setup documentation, updated README guidance,
  and repository workflow instructions in AGENTS.md.

## Get started

1. Download your platform binary and verify it against `checksums.txt`.
2. For agent guidance, verify and extract `weave-cli-skill.zip`; install its
   `weave-cli` folder in your agent's skill directory.
3. Invoke `$weave-cli` in Codex or `/weave-cli` in Claude Code.
4. To expose MCP tools, configure the agent to launch
   `weave --config /absolute/path/to/config.yaml mcp serve`.

A skill does not install the binary, supply credentials, or register MCP.
See the [complete quickstart](https://github.com/maximilien/weave-cli/blob/v0.18.0/docs/AGENT_QUICKSTART.md),
[skill installation guide](https://github.com/maximilien/weave-cli/blob/v0.18.0/docs/AGENT_SKILL.md),
and [MCP migration guide](https://github.com/maximilien/weave-cli/blob/v0.18.0/docs/MCP_CONSOLIDATION.md).

The separate weave-mcp repository is archived with migration notices; all new
MCP work belongs in weave-cli. Release binaries omit native OCR and Chroma;
use a source build for those integrations.

## Validation baseline

Local statement coverage is **84.36%** (24,031 / 28,485), above the 80% floor.
Prior Linux CI measured **84.03%**; platform totals differ. Skill format,
portable references, discovery links, shell examples, and mock CLI smoke checks
passed. This release adds packaging and documentation without Go code changes.
