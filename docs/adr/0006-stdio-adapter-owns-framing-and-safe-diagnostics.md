# Stdio adapter owns framing and safe diagnostics

**Status:** accepted

The stdio transport adapter will expose
`Serve(stdin, stdout, stderr, MCP facade) → process exit outcome`. It is the sole
owner of newline-delimited MCP JSON-RPC framing, stdout serialization, protocol-error
framing, stderr routing, and lifecycle cleanup. Stdout contains valid MCP messages
only; expected outcomes are emitted as protocol messages, and stderr uses only fixed
safe diagnostics for startup or broken-invariant conditions.

## Considered options

- Permit the launcher, facade, or lower modules to write diagnostics directly.
- Add a generic transport seam before a second transport exists.
- Centralize framing and safe diagnostics in the stdio adapter.

Distributed writes corrupt the protocol stream and make disclosure control non-local.
The selected adapter provides one deep transport implementation while leaving the MCP
facade independent enough for a future second transport adapter to justify a seam.
