# Argument admission separates malformed calls from operational outcomes

**Status:** accepted

The MCP facade will contain a private Argument Admission module with the interface
`Admit(tool call) → admitted invocation | Protocol Error`. It strictly validates tool
argument shape before Context Admission. Missing, wrong-type, empty, syntactically
invalid, or unexpected `context_id` arguments return JSON-RPC `-32602` with the fixed
message `invalid tool arguments` and no error data. A valid but unknown Named Context
returns a schema-valid blocked Public Result; a broken local invariant returns a fixed,
sanitized `-32603` Protocol Error.

## Considered options

- Treat every invalid or unknown context as one protocol-error path.
- Let each tool validate and serialize its own argument error.
- Admit strict call shape once, then classify operational outcomes separately.

The first choice erases useful operational truth; the second distributes safety and
disclosure rules. The selected module establishes one small argument seam, preserves
the Public-Result route for valid calls, and prevents reflected input or validator
details from leaking through a Protocol Error.
