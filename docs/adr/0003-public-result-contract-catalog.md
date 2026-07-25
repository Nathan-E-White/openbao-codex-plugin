# Public Result module bundles the result schema and vocabulary catalog

**Status:** accepted

The Public Result module will expose `Describe(tool) → published result contract` and
`Project(operational outcome) → projected public result`. Its implementation bundles a
versioned public-result JSON Schema and a release-owned Safe Reason Code catalog; it
owns vocabulary selection, schema versioning, validation, and the mapping from an
operational outcome to its Decision State and primary next action. The MCP facade reads
the published contract and forwards projected results but cannot select public values.

## Considered options

- Keep schema and vocabulary as prose or independently loaded files for each caller.
- Add a separate catalog module beside the Public Result module.
- Deepen the existing Public Result module with the bundled schema and catalog.

The first two choices distribute public-contract rules across callers and make the
result interface shallow. The selected module makes the schema artifact, vocabulary,
projection, and contract tests one source of locality while retaining a small two-
operation interface.
