## Raw Concept
**Task:**
Define core data structures for AI models

**Changes:**
- Defined ModelInfo, GGUFMetadata, and SafeTensorsMetadata

**Files:**
- internal/model/model.go

**Timestamp:** 2026-02-09

## Narrative
### Structure
`ModelInfo` serves as the central representation of a discovered model, aggregating generic file info with format-specific metadata (`GGUFMetadata` or `SafeTensorsMetadata`).

### Features
Includes comprehensive enums for `Format`, `SourceApp`, `LinkStatus`, and GGUF `QuantType`. The `QuantType` implementation includes helper methods for string representation and VRAM estimation (bits per weight).
