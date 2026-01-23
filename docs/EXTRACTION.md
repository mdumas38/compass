# Compass Extraction Grammar Spec

## Overview

Compass extracts candidates from transcript files using **marker-based extraction**. This approach provides:
- Deterministic extraction (same input → same output)
- Clear provenance (exact line numbers)
- Fast typing during capture

## Supported Markers

| Marker | Kind | Purpose |
|--------|------|---------|
| `IDEA:` | idea | An idea to evaluate |
| `TODO:` | todo | A task to consider |
| `TRY:` | try | Something to experiment with |
| `KEEP:` | keep | A building block to preserve |

Markers are **case-insensitive**: `IDEA:`, `idea:`, `Idea:` all work.

## Grammar

```
<marker-line>  := <marker> ":" <whitespace> <title>
<marker>       := "IDEA" | "TODO" | "TRY" | "KEEP"  (case-insensitive)
<title>        := <non-empty-text-until-newline>
<body>         := <lines-until-blank-or-next-marker>
```

## Extraction Rules

1. **Marker Detection**
   - Line must start with a marker followed by colon and whitespace
   - Everything after the marker becomes the `title`
   - Regex: `(?i)^(IDEA|TODO|TRY|KEEP):\s*(.+)$`

2. **Body Collection**
   - All lines following the marker until:
     - A blank line (line containing only whitespace)
     - Another marker line
     - End of file
   - Body is trimmed of leading/trailing whitespace

3. **Evidence Generation**
   - `evidence[0]` = the title
   - `evidence[1-2]` = first 2 non-empty body lines (if present)

4. **ID Generation**
   - Content-addressed: `sha256(kind + "\n" + title + "\n" + body)`
   - Normalized: trim whitespace, collapse multiple spaces
   - Truncated to 16 hex characters for readability

5. **Provenance Tracking**
   - `source_file`: filename (not full path)
   - `start_line`: line number of marker
   - `end_line`: line number of last body line (or marker line if no body)

## Examples

### Example 1: Idea with Body

**Input (transcript.txt):**
```
IDEA: Firejail as default sandbox
Use Firejail as a default hostile sandbox for evaluating repos.
It restricts namespaces and syscalls effectively.

Some other unrelated text here.
```

**Output:**
```json
{
  "id": "a1b2c3d4e5f67890",
  "kind": "idea",
  "title": "Firejail as default sandbox",
  "body": "Use Firejail as a default hostile sandbox for evaluating repos.\nIt restricts namespaces and syscalls effectively.",
  "evidence": [
    "Firejail as default sandbox",
    "Use Firejail as a default hostile sandbox for evaluating repos.",
    "It restricts namespaces and syscalls effectively."
  ],
  "provenance": {
    "source_file": "transcript.txt",
    "start_line": 1,
    "end_line": 3
  }
}
```

### Example 2: Multiple Markers

**Input:**
```
TODO: Review signal filter architecture
Make sure the controller pattern is clean.

IDEA: Add YouTube transcript ingestion
Could expand Compass to ingest from YouTube later.

KEEP: Local-first philosophy
Everything should work offline.
```

**Output:** 3 candidates extracted.

### Example 3: No Body

**Input:**
```
TRY: Test bubbletea viewport scrolling
```

**Output:**
```json
{
  "kind": "try",
  "title": "Test bubbletea viewport scrolling",
  "body": "",
  "evidence": ["Test bubbletea viewport scrolling"]
}
```

## Deduplication

- Same content (kind + title + body) produces same ID
- Ingesting duplicate content from different files:
  - Only one canonical candidate exists
  - Provenance tracks most recent source
  - Ingest event appended to inbox.jsonl (audit trail)

## File Conventions

- Transcript files should be `.txt` extension
- UTF-8 encoding assumed
- Line endings: LF or CRLF (handled transparently)

## Future Extensions (Not in v0)

- Heuristic fallback (bullet points, "I should..." sentences)
- Multi-line titles with continuation markers
- Nested/hierarchical ideas
- Rich metadata in marker syntax (tags, priority)
