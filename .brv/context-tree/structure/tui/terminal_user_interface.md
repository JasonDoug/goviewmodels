## Raw Concept
**Task:**
Implement the interactive TUI using Bubble Tea

**Files:**
- internal/tui/app.go

**Flow:**
Init -> Update (handle msgs/keys) -> View (render)

**Timestamp:** 2026-02-09

## Narrative
### Structure
The TUI follows the Elm Architecture (Model-Update-View) via the Bubble Tea framework. The `App` struct manages the global state, switching between Table, Detail, and Help views.

### Features
Uses `bubble-table` for a sortable/filterable list of models. Supports asynchronous operations like scanning and linking via `tea.Cmd`. Includes a detailed view for model metadata and VRAM estimation.
