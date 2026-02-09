## Raw Concept
**Task:**
Implement model file discovery and GGUF header parsing

**Files:**
- internal/scanner/gguf.go

**Flow:**
Open file -> Check Magic -> Read Version -> Parse KV Metadata -> Build GGUFMetadata

**Timestamp:** 2026-02-09

## Narrative
### Structure
The scanner logic is encapsulated in `internal/scanner`. `gguf.go` implements a robust binary parser for GGUF v2 and v3 headers.

### Features
The GGUF parser extracts architecture-specific metadata (context length, embedding length, etc.) and handles both little and big-endian formats. It uses sanity limits for strings and arrays to prevent OOM during parsing.
