# Archived Documentation

This directory preserves completed work and superseded planning/status snapshots.
Historical checkboxes are not proof of current behavior; active scope belongs
in the current roadmap.

## December 2026 cleanup

[Completed and superseded plans](planning-completed/2026-12/) include the
coverage campaign, prior roadmap/development plan, shipped backup design,
completed production audit, old release checklist, and standalone MCP gap plan.
Historical checkboxes and dates are preserved; unfinished scope carried forward
in the [current roadmap](../ROADMAP.md) must not be treated as completed.

## Archived Files

### Multi-Modal RAG Support (v0.9.4)

**Completed**: 2026-01-19
**Release**: v0.9.4

Files:
- `STATUS_TOP_K_IMAGES.md` - Feature status and implementation tracking
- `MULTIMODAL_RAG_SUPPORT.md` - Planning and implementation plan

**Summary**:
Implemented full multi-modal RAG support with `--top_k_images` flag, image collection creation with embeddings, and comprehensive integration tests across all VDBs.

**Key Achievements**:
- ✅ Fixed critical bug in image collection creation
- ✅ Implemented `--top_k_images` flag
- ✅ Added schema type detection
- ✅ Created 3 comprehensive integration test suites
- ✅ Multi-VDB support (Milvus, Weaviate, Chroma, Qdrant)

---

## Archive Guidelines

Documents should be moved here when:
1. Feature is fully implemented and released
2. Documentation is superseded by README.md or other main docs
3. Status tracking is complete (all tasks done)

Documents to keep in main docs/:
- Active planning documents
- Current roadmaps
- Ongoing status files
- Reference documentation

---

**Last Updated**: 2026-01-19
