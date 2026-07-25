# Local projection is a one-way presentation adapter

**Status:** accepted

The minimal local projection is an internal presentation adapter of the Public Result
module. It receives only a validated Public Result and renders an accessible
text-equivalent local projection; it cannot classify an operational outcome, select
vocabulary, call Context Admission, or create an alternate route. The current adapter
remains private because it is the only implementation, while its immutable
Public-Result input intentionally makes a later dashboard adapter straightforward to
add without changing operational behaviour.

## Considered options

- Let the MCP facade or dashboard recompute its own presentation state.
- Publish a generic presentation seam before a second adapter exists.
- Keep one private, one-way presentation adapter with a canonical Public-Result input.

The first option permits decision drift; the second creates a hypothetical seam. The
selected shape preserves locality now and leaves a low-cost path for two real adapters
(text and dashboard) to justify a shared seam later.
