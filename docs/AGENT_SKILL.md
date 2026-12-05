# Weave CLI skill for coding agents

The portable [weave-cli skill](../skills/weave-cli/SKILL.md) teaches agents to use
Weave for vector database inspection, document ingestion, search/RAG, and built-in
MCP setup. It uses the [Agent Skills format](https://agentskills.io/specification):
`SKILL.md` plus task-specific references, with optional Codex UI metadata.

The skill is guidance, not an executable or MCP connection. Install
[Weave CLI](https://github.com/maximilien/weave-cli#installation) separately;
use v0.17.0 or later for built-in MCP. Existing configuration and credentials
are still required to operate a real database.

## Install from a release ZIP

Download `weave-cli-skill.zip` and `checksums.txt` from
[v0.18.0 or later](https://github.com/maximilien/weave-cli/releases/tag/v0.18.0).
Verify the archive hash against `checksums.txt`, then extract it:

```bash
unzip weave-cli-skill.zip -d ./weave-skill
```

The archive contains `weave-cli/SKILL.md`, `references/`, and optional Codex UI
metadata. Copy the extracted `weave-cli` folder to `~/.agents/skills/` for Codex
or `~/.claude/skills/` for Claude Code. Inspect any existing `weave-cli` entry
before copying; preserve local modifications. On Windows use your ZIP extractor
and the equivalent user-profile skill directory for your agent.

For a combined CLI, skill, and MCP walkthrough, see the
[agent quickstart](AGENT_QUICKSTART.md).

## Use from this checkout

The canonical files live in `skills/weave-cli/`. Repository discovery paths
`.agents/skills/weave-cli` and `.claude/skills/weave-cli` are relative symlinks
to that directory, so both agents load the same instructions. Launch a new agent
session in this checkout after pulling these files.

- Codex: invoke `$weave-cli`, for example:
  `$weave-cli List collections in my configured local Weaviate database.`
- Claude Code: invoke `/weave-cli` with the same request.

Both agents can also discover the skill from its description when relevant.
The skill adds no tool permissions and does not change existing MCP settings.

## Install for other projects

From the root of this checkout, choose the agent you use. These commands create
an absolute symlink to the canonical skill; keep the checkout at that path.
`ln -s` refuses to replace an existing skill, so inspect any name collision first.

### Codex

```bash
mkdir -p "$HOME/.agents/skills"
ln -s "$(pwd)/skills/weave-cli" "$HOME/.agents/skills/weave-cli"
```

For a single other repository, copy the entire `skills/weave-cli` directory to
that project's `.agents/skills/weave-cli` instead.

### Claude Code

```bash
mkdir -p "$HOME/.claude/skills"
ln -s "$(pwd)/skills/weave-cli" "$HOME/.claude/skills/weave-cli"
```

For a single other repository, copy the entire directory to that project's
`.claude/skills/weave-cli` instead. Personal skills are local to the machine;
use the agent's documented repository or cloud distribution method for hosted
sessions.

### Other agents

Copy the whole `skills/weave-cli/` directory, including `references/`, to your
agent's documented Agent Skills location. Discovery paths and invocation syntax
vary by agent. If it does not support Agent Skills, provide `SKILL.md` and its
linked references as task context; this does not automatically register a skill.
On platforms or checkouts without working symlinks, copy the entire canonical
directory into the relevant discovery location and refresh that copy on updates.

Restart or refresh the agent's skill discovery after installing. Smoke-test with
a request to inspect `weave --help` and identify the configured target before
asking it to query a live database.

## Add an MCP connection when needed

A skill and MCP serve different purposes: the skill guides operation; an MCP
connection supplies callable tools. Use the skill with CLI access alone, an
existing Weave MCP connection, or both. Register the built-in server through your
agent's native MCP configuration; see the
[MCP reference](../skills/weave-cli/references/mcp.md) and
[migration guide](MCP_CONSOLIDATION.md). Do not install the archived weave-mcp
server.

## Maintain and validate

Edit only `skills/weave-cli/`; the repository discovery links share those files.
Check examples against the current binary's `--help`. Keep required operating
instructions and references inside the portable directory so copying it works
without the rest of the repository. Agent-specific installation instructions
belong here.

The skill adds no Go production code. The repository's normal lint, build, and
coverage gate still applies, including the overall 80% statement coverage floor.

Discovery and installation conventions were checked against the official
[Codex skill guide](https://developers.openai.com/codex/skills/) and
[Claude Code skill guide](https://code.claude.com/docs/en/skills).
