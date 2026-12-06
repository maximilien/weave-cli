# Release checklist

This is the reusable checklist for current releases. The completed v0.2.7
checklist is [archived](../archive/planning-completed/2026-12/RELEASE_CHECKLIST_v0.2.7.md).

1. Inspect the worktree and preserve unrelated changes. Review the changelog,
   compatibility changes, versioned release notes, README, and usage guides.
2. Run `./lint.sh`, `./build.sh`, and `./test.sh --coverage`; retain at least
   80% statement coverage. Validate dependencies and vulnerability findings
   according to [AGENTS.md](../../AGENTS.md).
3. Validate skill format, portable references, and both discovery links. Test
   the ZIP packaging step used by `.github/workflows/release.yml`.
4. Commit coherent changes, push after the local gate, and confirm Build,
   Test, Lint, and Security on the release commit. Tag the intended green SHA.
5. Monitor the Release workflow. Verify five platform binaries plus
   `weave-cli-skill.zip` and `checksums.txt` were published.
6. Download assets and verify checksums. Extract and validate the skill; compare
   it with tagged source. Smoke-test the native published binary's version,
   MCP initialization, tool discovery/invocation, and authenticated HTTP.
7. Publish clear release notes with version-pinned setup/migration links.
   Record actual platform validation; checksum checks do not mean every binary
   was executed locally. Verify release visibility and final repository state.

Release binaries omit native OCR and Chroma; document source-build requirements.
Do not infer that passing unit coverage replaces credentialed integration or
cloud deployment validation.
