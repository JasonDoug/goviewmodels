## Raw Concept
**Task:**
Document the high-level architecture and project structure of goviewmodels

**Files:**
- main.go
- cmd/
- internal/

**Flow:**
main.go -> cmd (Cobra) -> internal (Scanner/Repo/Model) -> TUI (Bubble Tea)

**Timestamp:** 2026-02-09

## Narrative
### Structure
The project follows a standard Go CLI layout. The `cmd/` directory contains Cobra command definitions, while `internal/` houses the core logic separated by concerns: `model` for data structures, `scanner` for file discovery, `repository` for model management, and `tui` for the user interface.

### Dependencies
Key dependencies include Cobra for CLI, Bubble Tea/Lipgloss for the TUI, and evertras/bubble-table for data presentation.

### Features
Supports discovery of GGUF and SafeTensors models across multiple AI applications (Ollama, LM Studio, etc.) and provides a centralized repository via hardlinking.
