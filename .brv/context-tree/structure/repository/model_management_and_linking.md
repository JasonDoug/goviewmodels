## Raw Concept
**Task:**
Manage a centralized library of model files using hardlinks

**Files:**
- internal/repository/repo.go

**Flow:**
Identify model -> Sanitize name -> Create hardlink (fallback to symlink) -> Update manifest

**Timestamp:** 2026-02-09

## Narrative
### Structure
The `Repository` in `internal/repository` manages a central directory (default `~/.goviewmodels/library`). It uses a JSON manifest to track linked models.

### Features
Implements smart linking: prefers hardlinks to save space but falls back to symlinks for cross-device moves. Includes sanitization for model names to ensure filesystem compatibility.
