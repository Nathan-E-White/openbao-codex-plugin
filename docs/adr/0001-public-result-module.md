# Public Result module owns classification and projection

**Status:** accepted

Issue 2 will use one in-process Public Result module whose interface accepts a sealed
operational outcome and returns the schema-valid Public Result with its text-equivalent
local projection. The MCP facade owns only malformed-invocation Protocol Errors and
forwards valid outcomes; it never assembles a Public Result. This keeps classification,
sanitization, target-scope omission, Decision State, Safe Reason Code ordering, schema
validation, and projection parity in one deep module.

## Considered options

- Put classification and serialization in the MCP facade.
- Let each caller assemble its own Public Result or local projection.
- Use one Public Result module.

The first two options make the interface shallow and distribute the safety rules across
callers. The selected module creates locality for contract changes and leverage for MCP,
text projection, and contract tests.
